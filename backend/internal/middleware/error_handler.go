package middleware

import (
	"log"

	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler adalah global error handler Fiber. Prinsip pentingnya:
// pesan error yang DITAMPILKAN ke client selalu generik & aman, sementara
// detail asli (termasuk stack/error internal) hanya ditulis ke log server.
// Ini mencegah kebocoran informasi (mis. versi driver DB, query SQL, path
// internal) yang bisa dimanfaatkan penyerang untuk reconnaissance.
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Terjadi kesalahan pada server"

	if fe, ok := err.(*fiber.Error); ok {
		code = fe.Code
		if code == fiber.StatusNotFound {
			message = "Resource tidak ditemukan"
		} else if code == fiber.StatusBadRequest {
			message = "Permintaan tidak valid"
		} else {
			message = fe.Message
		}
	}

	log.Printf("[ERROR] %s %s -> %d: %v", c.Method(), c.Path(), code, err)

	return utils.Error(c, code, message)
}
