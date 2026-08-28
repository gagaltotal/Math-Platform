package handlers

import (
	"strconv"

	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type ProgressHandler struct {
	progressRepo *repository.ProgressRepository
	courseRepo   *repository.CourseRepository
}

func NewProgressHandler(progressRepo *repository.ProgressRepository, courseRepo *repository.CourseRepository) *ProgressHandler {
	return &ProgressHandler{progressRepo: progressRepo, courseRepo: courseRepo}
}

// parseIDParam mem-parsing parameter route sebagai uint64 secara ketat.
// Jika parsing gagal, request ditolak — mencegah nilai non-numerik apa pun
// mengalir lebih jauh ke query database.
func parseIDParam(c *fiber.Ctx, name string) (uint64, error) {
	return strconv.ParseUint(c.Params(name), 10, 64)
}

func (h *ProgressHandler) Enroll(c *fiber.Ctx) error {
	userID, _ := middleware.CurrentUserID(c)
	courseID, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID course tidak valid")
	}

	if _, err := h.courseRepo.FindByID(courseID); err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Course tidak ditemukan")
	}

	if err := h.progressRepo.Enroll(userID, courseID); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal mendaftar ke course")
	}
	return utils.Success(c, fiber.StatusOK, "Berhasil mendaftar ke course", nil)
}

func (h *ProgressHandler) MyEnrollments(c *fiber.Ctx) error {
	userID, _ := middleware.CurrentUserID(c)
	list, err := h.progressRepo.ListEnrollmentsForUser(userID)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat data")
	}
	return utils.Success(c, fiber.StatusOK, "", list)
}

func (h *ProgressHandler) CompleteLesson(c *fiber.Ctx) error {
	userID, _ := middleware.CurrentUserID(c)
	lessonID, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID materi tidak valid")
	}

	if _, err := h.courseRepo.FindLessonByID(lessonID); err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Materi tidak ditemukan")
	}

	if err := h.progressRepo.MarkComplete(userID, lessonID); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal menyimpan progres")
	}
	return utils.Success(c, fiber.StatusOK, "Materi ditandai selesai", nil)
}

func (h *ProgressHandler) MyProgress(c *fiber.Ctx) error {
	userID, _ := middleware.CurrentUserID(c)
	list, err := h.progressRepo.ListForUser(userID)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat progres")
	}
	return utils.Success(c, fiber.StatusOK, "", list)
}
