package models

import "time"

// Upload mencatat setiap file yang diunggah. Nama file di disk (FileName)
// SELALU nama acak (UUID) yang digenerate server — never trust OriginalName
// untuk path filesystem, hanya untuk ditampilkan ke user.
type Upload struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	UserID       *uint64   `json:"user_id"`
	FileName     string    `gorm:"size:255;not null" json:"file_name"`
	OriginalName string    `gorm:"size:255;not null" json:"original_name"`
	MimeType     string    `gorm:"size:100;not null" json:"mime_type"`
	Size         int64     `gorm:"not null" json:"size"`
	Path         string    `gorm:"size:255;not null" json:"path"`
	CreatedAt    time.Time `json:"created_at"`
}

func (Upload) TableName() string { return "uploads" }

type PlaygroundHistory struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     *uint64   `json:"user_id"`
	Expression string    `gorm:"size:500;not null" json:"expression"`
	ResultText *string   `gorm:"size:500" json:"result_text"`
	CreatedAt  time.Time `json:"created_at"`
}

func (PlaygroundHistory) TableName() string { return "playground_history" }
