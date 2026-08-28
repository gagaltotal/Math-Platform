package middleware

import (
	"mathplatform-backend/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
)

// SecurityHeaders memasang security headers standar (mirip helm.js) plus
// Content-Security-Policy kustom. CSP ini secara khusus melarang eksekusi
// inline script & pemuatan resource dari domain tak dikenal — pertahanan
// berlapis terhadap XSS bahkan jika suatu saat ada celah di frontend.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Set("Cross-Origin-Resource-Policy", "same-site")
		c.Set(
			"Content-Security-Policy",
			"default-src 'self'; "+
				"img-src 'self' data: https:; "+
				"script-src 'none'; "+ // API murni JSON, tidak pernah merender script
				"style-src 'none'; "+
				"frame-ancestors 'none'; "+
				"object-src 'none'; "+
				"base-uri 'none'",
		)
		return c.Next()
	}
}

func Helmet() fiber.Handler {
	return helmet.New(helmet.Config{
		XSSProtection:      "0", // header lama & sudah deprecated, digantikan CSP di atas
		ContentTypeNosniff: "nosniff",
		XFrameOptions:      "DENY",
		HSTSMaxAge:         31536000,
		HSTSExcludeSubdomains: false,
	})
}

// CORS hanya mengizinkan origin frontend yang terdaftar secara eksplisit di
// ALLOWED_ORIGINS — TIDAK memakai wildcard "*", apalagi dikombinasi dengan
// AllowCredentials (kombinasi itu adalah celah keamanan klasik).
func CORS(cfg *config.Config) fiber.Handler {
	origins := ""
	for i, o := range cfg.AllowedOrigin {
		if i > 0 {
			origins += ","
		}
		origins += o
	}
	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true, // dibutuhkan agar cookie refresh token terkirim
		MaxAge:           600,
	})
}
