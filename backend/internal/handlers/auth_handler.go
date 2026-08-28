package handlers

import (
	"errors"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/services"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	cfg         *config.Config
	authService *services.AuthService
	userRepo    *repository.UserRepository
}

func NewAuthHandler(cfg *config.Config, authService *services.AuthService, userRepo *repository.UserRepository) *AuthHandler {
	return &AuthHandler{cfg: cfg, authService: authService, userRepo: userRepo}
}

type registerRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=120"`
	Email    string `json:"email" validate:"required,email,max=190"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email,max=190"`
	Password string `json:"password" validate:"required,min=1,max=72"`
}

const refreshCookieName = "refresh_token"

func (h *AuthHandler) setRefreshCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   h.cfg.IsProduction(),
		SameSite: "Strict",
		MaxAge:   int(h.cfg.RefreshTokenTTL.Seconds()),
	})
}

func (h *AuthHandler) clearRefreshCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   h.cfg.IsProduction(),
		SameSite: "Strict",
		MaxAge:   -1,
	})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	user, err := h.authService.Register(req.Name, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			return utils.Error(c, fiber.StatusConflict, err.Error())
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal membuat akun")
	}

	return utils.Success(c, fiber.StatusCreated, "Akun berhasil dibuat, silakan login", fiber.Map{
		"id": user.ID, "name": user.Name, "email": user.Email,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Format data tidak valid")
	}
	if err := middleware.Validate.Struct(req); err != nil {
		msgs := middleware.FormatValidationErrors(err)
		return utils.Error(c, fiber.StatusUnprocessableEntity, msgs[0])
	}

	pair, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return utils.Error(c, fiber.StatusUnauthorized, err.Error())
		}
		if errors.Is(err, services.ErrAccountInactive) {
			return utils.Error(c, fiber.StatusForbidden, err.Error())
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Gagal login")
	}

	h.setRefreshCookie(c, pair.RefreshToken)
	return utils.Success(c, fiber.StatusOK, "Login berhasil", fiber.Map{
		"access_token": pair.AccessToken,
		"user": fiber.Map{
			"id": pair.User.ID, "name": pair.User.Name, "email": pair.User.Email, "role": pair.User.Role,
		},
	})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	token := c.Cookies(refreshCookieName)
	pair, err := h.authService.RefreshSession(token)
	if err != nil {
		h.clearRefreshCookie(c)
		return utils.Error(c, fiber.StatusUnauthorized, "Sesi kedaluwarsa, silakan login kembali")
	}
	h.setRefreshCookie(c, pair.RefreshToken)
	return utils.Success(c, fiber.StatusOK, "Token diperbarui", fiber.Map{
		"access_token": pair.AccessToken,
		"user": fiber.Map{
			"id": pair.User.ID, "name": pair.User.Name, "email": pair.User.Email, "role": pair.User.Role,
		},
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	token := c.Cookies(refreshCookieName)
	_ = h.authService.Logout(token)
	h.clearRefreshCookie(c)
	return utils.Success(c, fiber.StatusOK, "Logout berhasil", nil)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID, _ := middleware.CurrentUserID(c)
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan")
	}
	return utils.Success(c, fiber.StatusOK, "", fiber.Map{
		"id": user.ID, "name": user.Name, "email": user.Email,
		"role": user.Role, "avatar_url": user.AvatarURL, "created_at": user.CreatedAt,
	})
}
