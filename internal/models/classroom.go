package models

import (
	"time"

	"gorm.io/datatypes"
)

// Classroom represents a single class/section in an institute (e.g. "5-A").
type Classroom struct {
	ID          uint           `gorm:"primaryKey"`
	InstituteID uint           `gorm:"not null;index"`

	Name         string            `gorm:"size:128;not null"` // e.g. "Class 5 A"
	Grade        string            `gorm:"size:32"`           // optional
	Section      string            `gorm:"size:32"`           // optional
	AcademicYear string            `gorm:"size:32;index"`     // e.g. "2025-2026"
	Capacity     int
	Meta         datatypes.JSONMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Classroom) TableName() string {
	return "classrooms"
}





