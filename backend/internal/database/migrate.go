package database

import (
	"embed"
	"fmt"
	"log"
	"sort"
	"strings"

	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type schemaMigration struct {
	Version string `gorm:"primaryKey;size:255"`
	AppliedAt string `gorm:"column:applied_at"`
}

func (schemaMigration) TableName() string { return "schema_migrations" }

// RunMigrations menjalankan semua file .sql di folder migrations/ secara
// berurutan berdasarkan nama file, dan mencatat versi yang sudah dijalankan
// di tabel schema_migrations agar idempotent (aman dijalankan berkali-kali
// setiap kali container start, tidak akan menjalankan migrasi yang sama dua kali).
func RunMigrations(db *gorm.DB) error {
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`).Error; err != nil {
		return fmt.Errorf("gagal membuat tabel schema_migrations: %w", err)
	}

	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("gagal membaca folder migrations: %w", err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var count int64
		if err := db.Model(&schemaMigration{}).Where("version = ?", name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue // sudah pernah dijalankan
		}

		content, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("gagal membaca migrasi %s: %w", name, err)
		}

		log.Printf("menjalankan migrasi: %s", name)
		if err := db.Transaction(func(tx *gorm.DB) error {
			// Setiap file migrasi bisa berisi lebih dari satu statement
			// dipisah ';' — dijalankan satu per satu dalam satu transaksi.
			statements := splitSQLStatements(string(content))
			for _, stmt := range statements {
				stmt = strings.TrimSpace(stmt)
				if stmt == "" {
					continue
				}
				if err := tx.Exec(stmt).Error; err != nil {
					return fmt.Errorf("gagal eksekusi statement pada %s: %w", name, err)
				}
			}
			return tx.Create(&schemaMigration{Version: name}).Error
		}); err != nil {
			return err
		}
	}

	return nil
}

func splitSQLStatements(sqlContent string) []string {
	return strings.Split(sqlContent, ";")
}
