package database

import (
	"fmt"
	"log"
	"time"

	"mathplatform-backend/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect membuka koneksi ke MySQL menggunakan GORM dengan prepared
// statements (parameter binding) selalu aktif — ini adalah pertahanan
// utama terhadap SQL Injection: parameter user TIDAK PERNAH digabung
// langsung ke string SQL di mana pun pada aplikasi ini.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	logLevel := logger.Silent
	if !cfg.IsProduction() {
		logLevel = logger.Warn
	}

	var db *gorm.DB
	var err error

	// Retry koneksi karena container MySQL biasanya butuh beberapa detik
	// lebih lama untuk siap dibanding container backend saat docker compose up.
	for attempt := 1; attempt <= 10; attempt++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger:                 logger.Default.LogMode(logLevel),
			DisableAutomaticPing:   false,
			PrepareStmt:            true,
			SkipDefaultTransaction: false,
		})
		if err == nil {
			break
		}
		log.Printf("percobaan koneksi database ke-%d gagal: %v — mencoba lagi dalam 3 detik", attempt, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal konek database setelah beberapa percobaan: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}
