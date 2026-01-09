package models

import (
	"time"

	"gorm.io/datatypes"
)

// TeacherProfile represents a teacher employed by an institute.
// Auth details live in the users table; this is the domain profile.
type TeacherProfile struct {
	ID          uint           `gorm:"primaryKey"`
	InstituteID uint           `gorm:"not null;index"` // multi-tenant
	UserID      uint           `gorm:"not null;uniqueIndex"` // one teacher profile per user

	EmployeeCode   string         `gorm:"size:64;index"` // optional, unique per institute logically
	Department     string         `gorm:"size:128"`
	Designation    string         `gorm:"size:128"`
	DateOfJoining  *time.Time
	Phone          string         `gorm:"size:32"`
	Meta           datatypes.JSONMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (TeacherProfile) TableName() string {
	return "teacher_profiles"
}





