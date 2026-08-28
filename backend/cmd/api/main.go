package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/database"
	"mathplatform-backend/internal/middleware"
	"mathplatform-backend/internal/router"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("gagal konek ke database: %v", err)
	}
	log.Println("berhasil konek ke database")

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("gagal menjalankan migrasi: %v", err)
	}
	log.Println("migrasi database selesai")

	app := fiber.New(fiber.Config{
		AppName:               "Math Learning Platform API",
		ErrorHandler:          middleware.ErrorHandler,
		DisableStartupMessage: false,
		ReadTimeout:           15 * time.Second,
		WriteTimeout:          15 * time.Second,
		IdleTimeout:           60 * time.Second,
		BodyLimit:             int(cfg.MaxUploadMB)*1024*1024 + (1024 * 1024), // sedikit buffer di atas batas upload
		// ServerHeader dikosongkan agar versi/nama framework tidak bocor
		// lewat header respons (mengurangi informasi bagi reconnaissance).
		ServerHeader:          "",
		DisableDefaultDate:    false,
		StrictRouting:         false,
		CaseSensitive:         false,
	})

	router.Setup(app, cfg, db)

	go func() {
		addr := ":" + cfg.AppPort
		log.Printf("server berjalan di %s (env=%s)", addr, cfg.AppEnv)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("server berhenti: %v", err)
		}
	}()

	// Graceful shutdown agar koneksi yang sedang berjalan sempat selesai
	// saat container di-stop (mis. oleh `docker compose down`).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("menerima sinyal shutdown, mematikan server...")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("error saat shutdown: %v", err)
	}
	log.Println("server berhenti dengan baik")
}
