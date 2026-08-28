package handlers

import (
	"errors"

	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/services"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AdminHandler struct {
	courseService *services.CourseService
	courseRepo    *repository.CourseRepository
	userRepo      *repository.UserRepository
}

func NewAdminHandler(courseService *services.CourseService, courseRepo *repository.CourseRepository, userRepo *repository.UserRepository) *AdminHandler {
	return &AdminHandler{courseService: courseService, courseRepo: courseRepo, userRepo: userRepo}
}

// --- Courses ---

type courseRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=190"`
	Description string `json:"description" validate:"max=5000"`
	Level       string `json:"level" validate:"required,oneof=dasar menengah lanjut expert"`
	Published   bool   `json:"published"`
	OrderIndex  int    `json:"order_index"`
}

func (h *AdminHandler) ListAllCourses(c *fiber.Ctx) error {
	courses, err := h.courseRepo.ListAllForAdmin()
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat daftar course")
	}
	return utils.Success(c, fiber.StatusOK, "", courses)
}

func (h *AdminHandler) GetCourseDetail(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	course, err := h.courseRepo.FindByIDWithContent(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.Error(c, fiber.StatusNotFound, "Course tidak ditemukan")
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat course")
	}
	return utils.Success(c, fiber.StatusOK, "", course)
}

func (h *AdminHandler) CreateCourse(c *fiber.Ctx) error {
	var req courseRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	course, err := h.courseService.CreateCourse(req.Title, req.Description, models.Level(req.Level))
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal membuat course")
	}
	return utils.Success(c, fiber.StatusCreated, "Course berhasil dibuat", course)
}

func (h *AdminHandler) UpdateCourse(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	var req courseRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	course, err := h.courseService.UpdateCourse(id, req.Title, req.Description, models.Level(req.Level), req.Published, req.OrderIndex)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.Error(c, fiber.StatusNotFound, "Course tidak ditemukan")
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui course")
	}
	return utils.Success(c, fiber.StatusOK, "Course berhasil diperbarui", course)
}

func (h *AdminHandler) DeleteCourse(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	if err := h.courseService.DeleteCourse(id); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal menghapus course")
	}
	return utils.Success(c, fiber.StatusOK, "Course berhasil dihapus", nil)
}

// --- Modules ---

type moduleRequest struct {
	Title      string `json:"title" validate:"required,min=2,max=190"`
	OrderIndex int    `json:"order_index"`
}

func (h *AdminHandler) CreateModule(c *fiber.Ctx) error {
	courseID, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID course tidak valid")
	}
	var req moduleRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	module, err := h.courseService.CreateModule(courseID, req.Title, req.OrderIndex)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return utils.Success(c, fiber.StatusCreated, "Modul berhasil dibuat", module)
}

func (h *AdminHandler) DeleteModule(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	if err := h.courseRepo.DeleteModule(id); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal menghapus modul")
	}
	return utils.Success(c, fiber.StatusOK, "Modul berhasil dihapus", nil)
}

// --- Lessons ---

type lessonRequest struct {
	Title           string `json:"title" validate:"required,min=2,max=190"`
	ContentMarkdown string `json:"content_markdown" validate:"max=100000"`
	OrderIndex      int    `json:"order_index"`
	IsFreePreview   bool   `json:"is_free_preview"`
}

func (h *AdminHandler) CreateLesson(c *fiber.Ctx) error {
	moduleID, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID modul tidak valid")
	}
	var req lessonRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	lesson, err := h.courseService.CreateLesson(moduleID, req.Title, req.ContentMarkdown, req.OrderIndex, req.IsFreePreview)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return utils.Success(c, fiber.StatusCreated, "Materi berhasil dibuat", lesson)
}

func (h *AdminHandler) UpdateLesson(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	var req lessonRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	lesson, err := h.courseService.UpdateLesson(id, req.Title, req.ContentMarkdown, req.OrderIndex, req.IsFreePreview)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.Error(c, fiber.StatusNotFound, "Materi tidak ditemukan")
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui materi")
	}
	return utils.Success(c, fiber.StatusOK, "Materi berhasil diperbarui", lesson)
}

func (h *AdminHandler) DeleteLesson(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	if err := h.courseRepo.DeleteLesson(id); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal menghapus materi")
	}
	return utils.Success(c, fiber.StatusOK, "Materi berhasil dihapus", nil)
}

// --- Users ---

func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}
	limit := 20
	users, total, err := h.userRepo.List(limit, (page-1)*limit)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memuat daftar pengguna")
	}
	return utils.SuccessWithMeta(c, fiber.StatusOK, "", users, fiber.Map{"total": total, "page": page, "limit": limit})
}

type updateRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=student admin"`
}

func (h *AdminHandler) UpdateUserRole(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	var req updateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	// Cegah admin menurunkan role dirinya sendiri secara tidak sengaja
	// sehingga tidak ada admin yang tersisa untuk mengelola sistem.
	currentUserID, _ := middleware.CurrentUserID(c)
	if currentUserID == id && req.Role != string(models.RoleAdmin) {
		return utils.Error(c, fiber.StatusBadRequest, "Anda tidak bisa mencabut role admin dari akun Anda sendiri")
	}

	if err := h.userRepo.UpdateRole(id, models.Role(req.Role)); err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui role")
	}
	return utils.Success(c, fiber.StatusOK, "Role pengguna berhasil diperbarui", nil)
}
