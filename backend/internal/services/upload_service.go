package services

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"

	"github.com/google/uuid"
)

var ErrUnsupportedFileType = errors.New("tipe file tidak didukung. Hanya JPG, PNG, atau WEBP yang diizinkan")
var ErrFileTooLarge = errors.New("ukuran file melebihi batas maksimum")

// allowedImageTypes memetakan MIME type HASIL DETEKSI KONTEN (bukan klaim
// client) ke ekstensi aman yang akan dipakai server. Ini pertahanan inti
// terhadap "upload bypass": penyerang bisa mengganti nama file jadi
// "malware.php.jpg" atau memalsukan header Content-Type, tapi tidak bisa
// memalsukan byte konten aktual file yang kita sniff di server.
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type UploadService struct {
	cfg        *config.Config
	uploadRepo *repository.UploadRepository
}

func NewUploadService(cfg *config.Config, uploadRepo *repository.UploadRepository) *UploadService {
	return &UploadService{cfg: cfg, uploadRepo: uploadRepo}
}

// SaveImage memvalidasi & menyimpan file gambar dengan langkah-langkah:
//  1. Batasi ukuran (dicek lagi di sini walau sudah dibatasi BodyLimit Fiber)
//  2. Sniff 512 byte pertama untuk deteksi MIME type SEBENARNYA
//  3. Tolak jika tipe terdeteksi bukan whitelist gambar
//  4. Generate nama file ACAK (UUID) dengan ekstensi dari hasil deteksi,
//     BUKAN dari nama file asli — mencegah path traversal & double-extension
//     trick (mis. "shell.php.jpg")
//  5. Simpan HANYA di dalam UploadDir yang sudah ditentukan server (tidak
//     ada bagian path yang berasal dari input user)
func (s *UploadService) SaveImage(fileHeader *multipart.FileHeader, userID *uint64) (*models.Upload, error) {
	maxBytes := s.cfg.MaxUploadMB * 1024 * 1024
	if fileHeader.Size > maxBytes {
		return nil, ErrFileTooLarge
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file yang diunggah")
	}
	defer src.Close()

	buf := make([]byte, 512)
	n, err := src.Read(buf)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("gagal membaca file yang diunggah")
	}
	detectedType := http.DetectContentType(buf[:n])
	// http.DetectContentType bisa mengembalikan mis. "image/jpeg" dengan
	// parameter tambahan pada kasus tertentu; normalisasi dengan memotong
	// bagian setelah ';' agar pencocokan whitelist konsisten.
	detectedType = strings.Split(detectedType, ";")[0]

	ext, ok := allowedImageTypes[detectedType]
	if !ok {
		return nil, ErrUnsupportedFileType
	}

	// Kembali ke awal file untuk disalin penuh ke disk.
	if seeker, ok := src.(io.Seeker); ok {
		_, _ = seeker.Seek(0, io.SeekStart)
	} else {
		src.Close()
		src, err = fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("gagal membuka ulang file")
		}
		defer src.Close()
	}

	randomName := uuid.NewString() + ext
	destDir := filepath.Join(s.cfg.UploadDir, "covers")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("gagal menyiapkan folder upload")
	}

	// filepath.Join + nama UUID yang kita generate sendiri => tidak pernah
	// ada input user yang menyentuh path filesystem, sehingga LFI/path
	// traversal lewat fitur upload ini secara struktural tidak mungkin.
	destPath := filepath.Join(destDir, randomName)

	dst, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan file")
	}
	defer dst.Close()

	written, err := io.Copy(dst, io.LimitReader(src, maxBytes+1))
	if err != nil {
		os.Remove(destPath)
		return nil, fmt.Errorf("gagal menulis file ke disk")
	}
	if written > maxBytes {
		os.Remove(destPath)
		return nil, ErrFileTooLarge
	}

	upload := &models.Upload{
		UserID:       userID,
		FileName:     randomName,
		OriginalName: sanitizeOriginalName(fileHeader.Filename),
		MimeType:     detectedType,
		Size:         written,
		Path:         "/uploads/covers/" + randomName,
	}
	if err := s.uploadRepo.Create(upload); err != nil {
		os.Remove(destPath)
		return nil, err
	}
	return upload, nil
}

// sanitizeOriginalName HANYA dipakai untuk ditampilkan ke user (metadata),
// TIDAK PERNAH dipakai sebagai path filesystem.
func sanitizeOriginalName(name string) string {
	name = filepath.Base(name) // buang seluruh komponen direktori
	name = strings.ReplaceAll(name, "\x00", "")
	if len(name) > 150 {
		name = name[:150]
	}
	return name
}
