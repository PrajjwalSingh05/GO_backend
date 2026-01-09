package models

// Role represents a user role in the system (global, not per-institute).
type Role struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"size:64;uniqueIndex;not null"`
}

// TableName returns the exact table name for the Role model.
func (Role) TableName() string {
	return "roles"
}
