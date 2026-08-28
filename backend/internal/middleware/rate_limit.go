package middleware

import (
	"time"

	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// GlobalLimiter membatasi jumlah request per IP secara umum — lapisan
// pertama pertahanan terhadap DoS/brute force sederhana.
func GlobalLimiter(max int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return utils.Error(c, fiber.StatusTooManyRequests, "Terlalu banyak permintaan, silakan coba lagi sebentar lagi")
		},
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})
}

// AuthLimiter jauh lebih ketat, khusus endpoint login/register, untuk
// mencegah brute force password & credential stuffing.
func AuthLimiter(max int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return utils.Error(c, fiber.StatusTooManyRequests, "Terlalu banyak percobaan. Silakan tunggu 1 menit sebelum mencoba lagi")
		},
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})
}

// PlaygroundLimiter membatasi endpoint evaluasi matematika, karena setiap
// request memicu komputasi di server (potensi vektor DoS jika tidak dibatasi).
func PlaygroundLimiter(max int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return utils.Error(c, fiber.StatusTooManyRequests, "Playground sedang sibuk, coba lagi sebentar")
		},
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})
}
