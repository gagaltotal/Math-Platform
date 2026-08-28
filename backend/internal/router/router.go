package router

import (
	"net/http"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/handlers"
	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/services"
	"mathplatform-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"gorm.io/gorm"
)

func Setup(app *fiber.App, cfg *config.Config, db *gorm.DB) {
	// --- Repositories ---
	userRepo := repository.NewUserRepository(db)
	courseRepo := repository.NewCourseRepository(db)
	progressRepo := repository.NewProgressRepository(db)
	uploadRepo := repository.NewUploadRepository(db)

	// --- Services ---
	authService := services.NewAuthService(cfg, userRepo)
	courseService := services.NewCourseService(courseRepo)
	uploadService := services.NewUploadService(cfg, uploadRepo)
	playgroundService := services.NewPlaygroundService(uploadRepo)

	// --- Handlers ---
	authHandler := handlers.NewAuthHandler(cfg, authService, userRepo)
	courseHandler := handlers.NewCourseHandler(courseRepo)
	progressHandler := handlers.NewProgressHandler(progressRepo, courseRepo)
	playgroundHandler := handlers.NewPlaygroundHandler(playgroundService)
	adminHandler := handlers.NewAdminHandler(courseService, courseRepo, userRepo)
	uploadHandler := handlers.NewUploadHandler(uploadService)

	// --- Middleware global ---
	app.Use(requestid.New())
	app.Use(fiberLogger.New(fiberLogger.Config{
		Format: "[${time}] ${status} ${method} ${path} (${latency}) reqid=${locals:requestid}\n",
	}))
	app.Use(compress.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.Helmet())
	app.Use(middleware.CORS(cfg))
	app.Use(middleware.GlobalLimiter(cfg.RateLimitGlobalMax))

	app.Get("/health", func(c *fiber.Ctx) error {
		return utils.Success(c, fiber.StatusOK, "OK", fiber.Map{"status": "healthy"})
	})

	// Static file serving untuk gambar yang diunggah. Filesystem middleware
	// di-scope KETAT ke folder uploads saja lewat http.Dir, Browse dimatikan
	// (tidak ada directory listing), dan tidak ada mapping dinamis dari
	// input user ke path lain di server — inilah yang mencegah LFI lewat
	// endpoint ini (path yang diminta selalu divalidasi net/http agar tidak
	// bisa keluar dari root direktori lewat "../").
	app.Use("/uploads", filesystem.New(filesystem.Config{
		Root:   http.Dir(cfg.UploadDir),
		Browse: false,
	}))

	api := app.Group("/api/v1")

	// --- Auth ---
	auth := api.Group("/auth")
	auth.Post("/register", middleware.AuthLimiter(cfg.RateLimitAuthMax), authHandler.Register)
	auth.Post("/login", middleware.AuthLimiter(cfg.RateLimitAuthMax), authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", authHandler.Logout)
	auth.Get("/me", middleware.RequireAuth(cfg.JWTAccessSecret), authHandler.Me)

	// --- Courses (publik, dengan optional auth untuk gating lesson) ---
	courses := api.Group("/courses", middleware.OptionalAuth(cfg.JWTAccessSecret))
	courses.Get("/", courseHandler.ListCourses)
	courses.Get("/:slug", courseHandler.GetCourseBySlug)
	courses.Get("/:slug/lessons/:lessonSlug", courseHandler.GetLesson)

	// --- Progress & enrollment (wajib login) ---
	protected := api.Group("", middleware.RequireAuth(cfg.JWTAccessSecret))
	protected.Post("/courses/:id/enroll", progressHandler.Enroll)
	protected.Get("/me/enrollments", progressHandler.MyEnrollments)
	protected.Post("/lessons/:id/complete", progressHandler.CompleteLesson)
	protected.Get("/me/progress", progressHandler.MyProgress)

	// --- Playground (publik tapi dibatasi rate limit lebih ketat) ---
	playground := api.Group("/playground", middleware.OptionalAuth(cfg.JWTAccessSecret), middleware.PlaygroundLimiter(30))
	playground.Post("/evaluate", playgroundHandler.Evaluate)
	playground.Post("/derivative", playgroundHandler.Derivative)
	playground.Post("/integral", playgroundHandler.Integral)

	// --- Admin (wajib login + role admin) ---
	admin := api.Group("/admin", middleware.RequireAuth(cfg.JWTAccessSecret), middleware.RequireRole(models.RoleAdmin))
	admin.Get("/courses", adminHandler.ListAllCourses)
	admin.Get("/courses/:id", adminHandler.GetCourseDetail)
	admin.Post("/courses", adminHandler.CreateCourse)
	admin.Put("/courses/:id", adminHandler.UpdateCourse)
	admin.Delete("/courses/:id", adminHandler.DeleteCourse)
	admin.Post("/courses/:id/modules", adminHandler.CreateModule)
	admin.Delete("/modules/:id", adminHandler.DeleteModule)
	admin.Post("/modules/:id/lessons", adminHandler.CreateLesson)
	admin.Put("/lessons/:id", adminHandler.UpdateLesson)
	admin.Delete("/lessons/:id", adminHandler.DeleteLesson)
	admin.Post("/upload", uploadHandler.UploadCoverImage)
	admin.Get("/users", adminHandler.ListUsers)
	admin.Patch("/users/:id/role", adminHandler.UpdateUserRole)

	// Fallback 404 JSON yang konsisten dengan format response API lainnya.
	app.Use(func(c *fiber.Ctx) error {
		return utils.Error(c, fiber.StatusNotFound, "Endpoint tidak ditemukan")
	})
}
