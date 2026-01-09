package models

import (
	"time"

	"gorm.io/datatypes"
)

// Subject represents an academic subject (e.g. Mathematics).
type Subject struct {
	ID          uint           `gorm:"primaryKey"`
	InstituteID uint           `gorm:"not null;index"`

	Code        string            `gorm:"size:64;not null"` // unique per institute logically
	Name        string            `gorm:"size:255;not null"`
	Description string            `gorm:"type:text"`
	IsElective  bool              `gorm:"not null;default:false"`
	Meta        datatypes.JSONMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Subject) TableName() string {
	return "subjects"
}





