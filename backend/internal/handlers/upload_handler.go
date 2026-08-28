package handlers

import (
	"errors"

	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/services"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type UploadHandler struct {
	uploadService *services.UploadService
}

func NewUploadHandler(uploadService *services.UploadService) *UploadHandler {
	return &UploadHandler{uploadService: uploadService}
}

// UploadCoverImage khusus dipakai admin untuk mengunggah cover course.
// Validasi tipe file SEBENARNYA (content sniffing) dilakukan di dalam
// services.UploadService — handler ini hanya meneruskan file yang diterima
// Fiber dan menerjemahkan error menjadi respons HTTP yang sesuai.
func (h *UploadHandler) UploadCoverImage(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "File tidak ditemukan pada request")
	}

	var userID *uint64
	if uid, ok := middleware.CurrentUserID(c); ok {
		userID = &uid
	}

	upload, err := h.uploadService.SaveImage(fileHeader, userID)
	if err != nil {
		if errors.Is(err, services.ErrUnsupportedFileType) || errors.Is(err, services.ErrFileTooLarge) {
			return utils.Error(c, fiber.StatusUnprocessableEntity, err.Error())
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal mengunggah file")
	}

	return utils.Success(c, fiber.StatusCreated, "File berhasil diunggah", fiber.Map{
		"url":  upload.Path,
		"name": upload.OriginalName,
		"size": upload.Size,
	})
}
