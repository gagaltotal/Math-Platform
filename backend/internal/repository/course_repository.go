package repository

import (
	"mathplatform-backend/internal/models"

	"gorm.io/gorm"
)

type CourseRepository struct{ db *gorm.DB }

func NewCourseRepository(db *gorm.DB) *CourseRepository { return &CourseRepository{db: db} }

func (r *CourseRepository) ListPublished(level string) ([]models.Course, error) {
	q := r.db.Where("published = ?", true)
	if level != "" {
		q = q.Where("level = ?", level)
	}
	var courses []models.Course
	if err := q.Order("order_index ASC, created_at DESC").Find(&courses).Error; err != nil {
		return nil, err
	}
	return courses, nil
}

func (r *CourseRepository) ListAllForAdmin() ([]models.Course, error) {
	var courses []models.Course
	if err := r.db.Order("order_index ASC, created_at DESC").Find(&courses).Error; err != nil {
		return nil, err
	}
	return courses, nil
}

func (r *CourseRepository) FindBySlugWithContent(slug string) (*models.Course, error) {
	var c models.Course
	err := r.db.
		Preload("Modules", func(db *gorm.DB) *gorm.DB { return db.Order("order_index ASC") }).
		Preload("Modules.Lessons", func(db *gorm.DB) *gorm.DB { return db.Order("order_index ASC") }).
		Where("slug = ?", slug).
		First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindByIDWithContent mengambil satu course beserta seluruh modul & lesson
// di dalamnya TANPA memfilter status published — dipakai khusus halaman
// admin (yang sudah dilindungi middleware.RequireRole(admin)) untuk
// mengelola konten, termasuk course yang masih berstatus draft.
func (r *CourseRepository) FindByIDWithContent(id uint64) (*models.Course, error) {
	var c models.Course
	err := r.db.
		Preload("Modules", func(db *gorm.DB) *gorm.DB { return db.Order("order_index ASC") }).
		Preload("Modules.Lessons", func(db *gorm.DB) *gorm.DB { return db.Order("order_index ASC") }).
		First(&c, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CourseRepository) FindByID(id uint64) (*models.Course, error) {
	var c models.Course
	if err := r.db.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CourseRepository) SlugExists(slug string) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Course{}).Where("slug = ?", slug).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CourseRepository) Create(c *models.Course) error { return r.db.Create(c).Error }
func (r *CourseRepository) Save(c *models.Course) error   { return r.db.Save(c).Error }
func (r *CourseRepository) Delete(id uint64) error {
	return r.db.Delete(&models.Course{}, "id = ?", id).Error
}

// --- Modules ---

func (r *CourseRepository) CreateModule(m *models.Module) error { return r.db.Create(m).Error }
func (r *CourseRepository) SaveModule(m *models.Module) error   { return r.db.Save(m).Error }
func (r *CourseRepository) DeleteModule(id uint64) error {
	return r.db.Delete(&models.Module{}, "id = ?", id).Error
}
func (r *CourseRepository) FindModuleByID(id uint64) (*models.Module, error) {
	var m models.Module
	if err := r.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// --- Lessons ---

func (r *CourseRepository) CreateLesson(l *models.Lesson) error { return r.db.Create(l).Error }
func (r *CourseRepository) SaveLesson(l *models.Lesson) error   { return r.db.Save(l).Error }
func (r *CourseRepository) DeleteLesson(id uint64) error {
	return r.db.Delete(&models.Lesson{}, "id = ?", id).Error
}
func (r *CourseRepository) FindLessonByID(id uint64) (*models.Lesson, error) {
	var l models.Lesson
	if err := r.db.First(&l, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &l, nil
}
func (r *CourseRepository) FindLessonBySlug(moduleID uint64, slug string) (*models.Lesson, error) {
	var l models.Lesson
	if err := r.db.Where("module_id = ? AND slug = ?", moduleID, slug).First(&l).Error; err != nil {
		return nil, err
	}
	return &l, nil
}

// FindLessonByCourseAndSlug mencari lesson lewat course_slug + lesson_slug
// sekaligus memvalidasi kepemilikan modul->course lewat JOIN parameterized,
// dipakai endpoint publik GET /courses/:slug/lessons/:lessonSlug.
func (r *CourseRepository) FindLessonByCourseAndSlug(courseSlug, lessonSlug string) (*models.Lesson, *models.Course, error) {
	var course models.Course
	if err := r.db.Where("slug = ?", courseSlug).First(&course).Error; err != nil {
		return nil, nil, err
	}
	var lesson models.Lesson
	err := r.db.
		Joins("JOIN modules ON modules.id = lessons.module_id").
		Where("modules.course_id = ? AND lessons.slug = ?", course.ID, lessonSlug).
		First(&lesson).Error
	if err != nil {
		return nil, nil, err
	}
	return &lesson, &course, nil
}
