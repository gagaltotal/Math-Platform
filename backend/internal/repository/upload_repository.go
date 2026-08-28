package repository

import (
	"mathplatform-backend/internal/models"

	"gorm.io/gorm"
)

type UploadRepository struct{ db *gorm.DB }

func NewUploadRepository(db *gorm.DB) *UploadRepository { return &UploadRepository{db: db} }

func (r *UploadRepository) Create(u *models.Upload) error { return r.db.Create(u).Error }

func (r *UploadRepository) SavePlaygroundHistory(h *models.PlaygroundHistory) error {
	return r.db.Create(h).Error
}
