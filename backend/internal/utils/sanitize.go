package utils

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	// ugcPolicy: kebijakan sanitasi HTML "user generated content" — dipakai
	// sebagai pertahanan berlapis untuk field yang menyimpan teks yang nanti
	// dirender sebagai Markdown di frontend. Walau hanya admin yang boleh
	// menulis materi (role-gated), field ini tetap disanitasi di backend
	// sebagai defense-in-depth terhadap XSS tersimpan (stored XSS).
	ugcPolicy = bluemonday.UGCPolicy()

	// strictPolicy: melucuti SEMUA tag HTML — dipakai untuk field teks
	// polos seperti nama, judul, deskripsi singkat.
	strictPolicy = bluemonday.StrictPolicy()

	slugInvalidChars = regexp.MustCompile(`[^a-z0-9\-]+`)
	multiDash        = regexp.MustCompile(`\-{2,}`)
)

// SanitizeRichText membersihkan HTML berbahaya dari teks panjang (mis. isi
// materi) tapi tetap mengizinkan tag dasar yang aman.
func SanitizeRichText(input string) string {
	return ugcPolicy.Sanitize(input)
}

// SanitizePlainText melucuti seluruh tag HTML dari field teks pendek.
func SanitizePlainText(input string) string {
	return strings.TrimSpace(strictPolicy.Sanitize(input))
}

// Slugify mengubah judul menjadi slug URL yang aman (lowercase, hanya
// alfanumerik dan dash). Dipakai untuk course/module/lesson slug agar
// tidak pernah ada karakter yang bisa disalahgunakan untuk path traversal
// atau injeksi saat slug dipakai pada URL/query.
func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	s = strings.ReplaceAll(s, " ", "-")
	s = slugInvalidChars.ReplaceAllString(s, "")
	s = multiDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "item"
	}
	return s
}

// SafeFileExt mengambil ekstensi file dari nama asli TAPI hanya dipakai
// untuk kosmetik penamaan; validasi tipe file sesungguhnya selalu memakai
// content-sniffing (lihat services/upload_service.go), bukan ekstensi yang
// diklaim client, karena ekstensi mudah dipalsukan (upload bypass).
func SafeFileExt(filename string) string {
	ext := filepath.Ext(filename)
	ext = strings.ToLower(ext)
	// Cegah null byte injection & path traversal pada nama file.
	ext = strings.ReplaceAll(ext, "\x00", "")
	ext = strings.ReplaceAll(ext, "/", "")
	ext = strings.ReplaceAll(ext, "\\", "")
	ext = strings.ReplaceAll(ext, "..", "")
	if len(ext) > 10 {
		ext = ext[:10]
	}
	return ext
}
