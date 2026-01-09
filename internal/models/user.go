package models

import "time"

// User represents an application user, scoped to an institute and linked to a role.
type User struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"` // multi-tenant: which institute this user belongs to
	RoleID      uint `gorm:"not null;index"` // foreign key to roles.id

	UID          string `gorm:"size:100;uniqueIndex;not null"` // login identifier
	Email        string `gorm:"size:255;uniqueIndex;not null"` // primary email
	Name         string `gorm:"size:255;not null"`             // full name
	PasswordHash string `gorm:"size:255;not null"`             // bcrypt hash

	// AuthToken is a per-user opaque token used for API authentication.
	// It is generated on login and can be rotated on subsequent logins.
	AuthToken string `gorm:"size:255;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName returns the exact table name for the User model.
func (User) TableName() string {
	return "users"
}
