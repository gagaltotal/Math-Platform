package middleware

import (
	"strings"

	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

const (
	LocalsUserID = "userID"
	LocalsRole   = "userRole"
)

// RequireAuth memvalidasi JWT access token dari header Authorization: Bearer.
// Token TIDAK diambil dari query string / body agar tidak tersimpan di log
// akses server atau history browser.
func RequireAuth(accessSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return utils.Error(c, fiber.StatusUnauthorized, "Silakan login terlebih dahulu")
		}
		tokenString := strings.TrimPrefix(header, "Bearer ")

		claims, err := utils.ParseAccessToken(accessSecret, tokenString)
		if err != nil {
			return utils.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid atau sudah kedaluwarsa")
		}

		c.Locals(LocalsUserID, claims.UserID)
		c.Locals(LocalsRole, claims.Role)
		return c.Next()
	}
}

// OptionalAuth mengisi context user jika token valid ada, tapi tidak
// menolak request jika tidak ada (dipakai untuk endpoint publik yang
// perilakunya sedikit berbeda untuk user yang login, mis. playground).
func OptionalAuth(accessSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header != "" && strings.HasPrefix(header, "Bearer ") {
			tokenString := strings.TrimPrefix(header, "Bearer ")
			if claims, err := utils.ParseAccessToken(accessSecret, tokenString); err == nil {
				c.Locals(LocalsUserID, claims.UserID)
				c.Locals(LocalsRole, claims.Role)
			}
		}
		return c.Next()
	}
}

// RequireRole hanya boleh dipakai SETELAH RequireAuth. Melakukan otorisasi
// berbasis role di level server — frontend boleh saja menyembunyikan
// tombol admin, tapi keputusan akses yang sesungguhnya selalu di backend.
func RequireRole(roles ...models.Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleVal := c.Locals(LocalsRole)
		role, ok := roleVal.(models.Role)
		if !ok {
			return utils.Error(c, fiber.StatusForbidden, "Akses ditolak")
		}
		for _, r := range roles {
			if role == r {
				return c.Next()
			}
		}
		return utils.Error(c, fiber.StatusForbidden, "Anda tidak memiliki izin untuk mengakses resource ini")
	}
}

func CurrentUserID(c *fiber.Ctx) (uint64, bool) {
	v, ok := c.Locals(LocalsUserID).(uint64)
	return v, ok
}
