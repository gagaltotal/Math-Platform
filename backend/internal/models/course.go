package models

import "time"

type Level string

const (
	LevelDasar    Level = "dasar"
	LevelMenengah Level = "menengah"
	LevelLanjut   Level = "lanjut"
	LevelExpert   Level = "expert"
)

func (l Level) Valid() bool {
	switch l {
	case LevelDasar, LevelMenengah, LevelLanjut, LevelExpert:
		return true
	}
	return false
}

type Course struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	Title          string    `gorm:"size:190;not null" json:"title"`
	Slug           string    `gorm:"size:190;not null;uniqueIndex" json:"slug"`
	Description    string    `gorm:"type:text" json:"description"`
	Level          Level     `gorm:"type:enum('dasar','menengah','lanjut','expert');not null;default:dasar" json:"level"`
	CoverImageURL  *string   `gorm:"size:255" json:"cover_image_url"`
	Published      bool      `gorm:"not null;default:false" json:"published"`
	OrderIndex     int       `gorm:"not null;default:0" json:"order_index"`
	Modules        []Module  `gorm:"foreignKey:CourseID" json:"modules,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Course) TableName() string { return "courses" }

type Module struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	CourseID   uint64    `gorm:"not null;index" json:"course_id"`
	Title      string    `gorm:"size:190;not null" json:"title"`
	Slug       string    `gorm:"size:190;not null" json:"slug"`
	OrderIndex int       `gorm:"not null;default:0" json:"order_index"`
	Lessons    []Lesson  `gorm:"foreignKey:ModuleID" json:"lessons,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Module) TableName() string { return "modules" }

type Lesson struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	ModuleID         uint64    `gorm:"not null;index" json:"module_id"`
	Title            string    `gorm:"size:190;not null" json:"title"`
	Slug             string    `gorm:"size:190;not null" json:"slug"`
	ContentMarkdown  string    `gorm:"type:mediumtext" json:"content_markdown"`
	OrderIndex       int       `gorm:"not null;default:0" json:"order_index"`
	DurationMinutes  *int      `json:"duration_minutes"`
	IsFreePreview    bool      `gorm:"not null;default:false" json:"is_free_preview"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Lesson) TableName() string { return "lessons" }

type Enrollment struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     uint64    `gorm:"not null;uniqueIndex:uq_enroll" json:"user_id"`
	CourseID   uint64    `gorm:"not null;uniqueIndex:uq_enroll" json:"course_id"`
	EnrolledAt time.Time `json:"enrolled_at"`
}

func (Enrollment) TableName() string { return "enrollments" }

type UserProgress struct {
	ID          uint64     `gorm:"primaryKey" json:"id"`
	UserID      uint64     `gorm:"not null;uniqueIndex:uq_progress" json:"user_id"`
	LessonID    uint64     `gorm:"not null;uniqueIndex:uq_progress" json:"lesson_id"`
	Completed   bool       `gorm:"not null;default:false" json:"completed"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (UserProgress) TableName() string { return "user_progress" }
