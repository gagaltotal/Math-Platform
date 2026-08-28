package services

import (
	"fmt"

	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/utils"
)

type CourseService struct {
	repo *repository.CourseRepository
}

func NewCourseService(repo *repository.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

func (s *CourseService) uniqueCourseSlug(title string) (string, error) {
	base := utils.Slugify(title)
	slug := base
	for i := 1; i < 100; i++ {
		exists, err := s.repo.SlugExists(slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	return "", fmt.Errorf("gagal membuat slug unik")
}

func (s *CourseService) CreateCourse(title, description string, level models.Level) (*models.Course, error) {
	if !level.Valid() {
		return nil, fmt.Errorf("level tidak valid")
	}
	slug, err := s.uniqueCourseSlug(title)
	if err != nil {
		return nil, err
	}
	course := &models.Course{
		Title:       utils.SanitizePlainText(title),
		Slug:        slug,
		Description: utils.SanitizeRichText(description),
		Level:       level,
		Published:   false,
	}
	if err := s.repo.Create(course); err != nil {
		return nil, err
	}
	return course, nil
}

func (s *CourseService) UpdateCourse(id uint64, title, description string, level models.Level, published bool, orderIndex int) (*models.Course, error) {
	course, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if !level.Valid() {
		return nil, fmt.Errorf("level tidak valid")
	}
	course.Title = utils.SanitizePlainText(title)
	course.Description = utils.SanitizeRichText(description)
	course.Level = level
	course.Published = published
	course.OrderIndex = orderIndex
	if err := s.repo.Save(course); err != nil {
		return nil, err
	}
	return course, nil
}

func (s *CourseService) DeleteCourse(id uint64) error {
	return s.repo.Delete(id)
}

func (s *CourseService) CreateModule(courseID uint64, title string, orderIndex int) (*models.Module, error) {
	if _, err := s.repo.FindByID(courseID); err != nil {
		return nil, fmt.Errorf("course tidak ditemukan")
	}
	module := &models.Module{
		CourseID:   courseID,
		Title:      utils.SanitizePlainText(title),
		Slug:       utils.Slugify(title),
		OrderIndex: orderIndex,
	}
	if err := s.repo.CreateModule(module); err != nil {
		return nil, err
	}
	return module, nil
}

func (s *CourseService) CreateLesson(moduleID uint64, title, contentMarkdown string, orderIndex int, isFreePreview bool) (*models.Lesson, error) {
	if _, err := s.repo.FindModuleByID(moduleID); err != nil {
		return nil, fmt.Errorf("modul tidak ditemukan")
	}
	lesson := &models.Lesson{
		ModuleID:        moduleID,
		Title:           utils.SanitizePlainText(title),
		Slug:            utils.Slugify(title),
		ContentMarkdown: utils.SanitizeRichText(contentMarkdown),
		OrderIndex:      orderIndex,
		IsFreePreview:   isFreePreview,
	}
	if err := s.repo.CreateLesson(lesson); err != nil {
		return nil, err
	}
	return lesson, nil
}

func (s *CourseService) UpdateLesson(id uint64, title, contentMarkdown string, orderIndex int, isFreePreview bool) (*models.Lesson, error) {
	lesson, err := s.repo.FindLessonByID(id)
	if err != nil {
		return nil, err
	}
	lesson.Title = utils.SanitizePlainText(title)
	lesson.ContentMarkdown = utils.SanitizeRichText(contentMarkdown)
	lesson.OrderIndex = orderIndex
	lesson.IsFreePreview = isFreePreview
	if err := s.repo.SaveLesson(lesson); err != nil {
		return nil, err
	}
	return lesson, nil
}
