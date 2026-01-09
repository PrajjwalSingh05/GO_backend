package models

import (
	"time"

	"gorm.io/datatypes"
)

// StudentProfile represents a student enrolled at an institute.
type StudentProfile struct {
	ID          uint           `gorm:"primaryKey"`
	InstituteID uint           `gorm:"not null;index"`
	UserID      uint           `gorm:"not null;uniqueIndex"`

	AdmissionNo   string            `gorm:"size:64;index"` // unique per institute logically
	DateOfBirth   *time.Time
	Gender        string            `gorm:"size:16"`
	GuardianName  string            `gorm:"size:255"`
	GuardianPhone string            `gorm:"size:32"`
	Address       string            `gorm:"type:text"`
	Meta          datatypes.JSONMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (StudentProfile) TableName() string {
	return "student_profiles"
}





