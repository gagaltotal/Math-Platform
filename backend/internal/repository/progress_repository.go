package repository

import (
	"time"

	"mathplatform-backend/internal/models"

	"gorm.io/gorm"
)

type ProgressRepository struct{ db *gorm.DB }

func NewProgressRepository(db *gorm.DB) *ProgressRepository { return &ProgressRepository{db: db} }

func (r *ProgressRepository) MarkComplete(userID, lessonID uint64) error {
	now := time.Now()
	progress := models.UserProgress{
		UserID:      userID,
		LessonID:    lessonID,
		Completed:   true,
		CompletedAt: &now,
	}
	return r.db.
		Where("user_id = ? AND lesson_id = ?", userID, lessonID).
		Assign(progress).
		FirstOrCreate(&progress).Error
}

func (r *ProgressRepository) ListForUser(userID uint64) ([]models.UserProgress, error) {
	var progress []models.UserProgress
	if err := r.db.Where("user_id = ?", userID).Find(&progress).Error; err != nil {
		return nil, err
	}
	return progress, nil
}

func (r *ProgressRepository) Enroll(userID, courseID uint64) error {
	enrollment := models.Enrollment{UserID: userID, CourseID: courseID, EnrolledAt: time.Now()}
	return r.db.
		Where("user_id = ? AND course_id = ?", userID, courseID).
		FirstOrCreate(&enrollment).Error
}

func (r *ProgressRepository) IsEnrolled(userID, courseID uint64) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Enrollment{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ProgressRepository) ListEnrollmentsForUser(userID uint64) ([]models.Enrollment, error) {
	var list []models.Enrollment
	if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
