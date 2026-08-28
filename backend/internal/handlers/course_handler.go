package handlers

import (
	"errors"

	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CourseHandler struct {
	courseRepo *repository.CourseRepository
}

func NewCourseHandler(courseRepo *repository.CourseRepository) *CourseHandler {
	return &CourseHandler{courseRepo: courseRepo}
}

// ListCourses adalah endpoint publik: hanya course yang published yang
// ditampilkan. Parameter "level" divalidasi terhadap whitelist enum yang
// diketahui sebelum dipakai pada query (walau GORM juga sudah otomatis
// memparameterisasi, validasi enum di sini mencegah query yang salah makna).
func (h *CourseHandler) ListCourses(c *fiber.Ctx) error {
	level := c.Query("level", "")
	allowedLevels := map[string]bool{"": true, "dasar": true, "menengah": true, "lanjut": true, "expert": true}
	if !allowedLevels[level] {
		return utils.Error(c, fiber.StatusBadRequest, "Level tidak valid")
	}

	courses, err := h.courseRepo.ListPublished(level)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat daftar course")
	}
	return utils.Success(c, fiber.StatusOK, "", courses)
}

func (h *CourseHandler) GetCourseBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	course, err := h.courseRepo.FindBySlugWithContent(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.Error(c, fiber.StatusNotFound, "Course tidak ditemukan")
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat course")
	}
	if !course.Published {
		return utils.Error(c, fiber.StatusNotFound, "Course tidak ditemukan")
	}

	// Sembunyikan isi materi (content_markdown) di level daftar lesson —
	// hanya judul & metadata yang tampil sebelum user membuka lesson
	// spesifik. Ini juga mengurangi ukuran payload daftar course.
	for mi := range course.Modules {
		for li := range course.Modules[mi].Lessons {
			course.Modules[mi].Lessons[li].ContentMarkdown = ""
		}
	}

	return utils.Success(c, fiber.StatusOK, "", course)
}

// GetLesson mengembalikan isi lengkap satu lesson. Lesson yang bukan free
// preview hanya bisa diakses oleh user yang sudah login (RequireAuth
// dipasang secara opsional di layer router: kita cek status login di sini
// via OptionalAuth supaya bisa memberi pesan yang tepat).
func (h *CourseHandler) GetLesson(c *fiber.Ctx) error {
	courseSlug := c.Params("slug")
	lessonSlug := c.Params("lessonSlug")

	lesson, course, err := h.courseRepo.FindLessonByCourseAndSlug(courseSlug, lessonSlug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.Error(c, fiber.StatusNotFound, "Materi tidak ditemukan")
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat materi")
	}
	if !course.Published {
		return utils.Error(c, fiber.StatusNotFound, "Materi tidak ditemukan")
	}

	_, isLoggedIn := middleware.CurrentUserID(c)
	if !lesson.IsFreePreview && !isLoggedIn {
		return utils.Error(c, fiber.StatusUnauthorized, "Silakan login untuk mengakses materi ini")
	}

	return utils.Success(c, fiber.StatusOK, "", lesson)
}
