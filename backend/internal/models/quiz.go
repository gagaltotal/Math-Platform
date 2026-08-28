package models

type Quiz struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	LessonID  uint64     `gorm:"not null;index" json:"lesson_id"`
	Title     string     `gorm:"size:190;not null" json:"title"`
	Questions []Question `gorm:"foreignKey:QuizID" json:"questions,omitempty"`
}

func (Quiz) TableName() string { return "quizzes" }

type Question struct {
	ID           uint64   `gorm:"primaryKey" json:"id"`
	QuizID       uint64   `gorm:"not null;index" json:"quiz_id"`
	QuestionText string   `gorm:"type:text;not null" json:"question_text"`
	OrderIndex   int      `gorm:"not null;default:0" json:"order_index"`
	Options      []Option `gorm:"foreignKey:QuestionID" json:"options,omitempty"`
}

func (Question) TableName() string { return "questions" }

type Option struct {
	ID         uint64 `gorm:"primaryKey" json:"id"`
	QuestionID uint64 `gorm:"not null;index" json:"question_id"`
	OptionText string `gorm:"size:255;not null" json:"option_text"`
	// IsCorrect sengaja json:"-" agar tidak bocor ke client saat kuis
	// sedang dikerjakan (jawaban tidak boleh terlihat di response publik).
	IsCorrect bool `gorm:"not null;default:false" json:"-"`
}

func (Option) TableName() string { return "options" }
