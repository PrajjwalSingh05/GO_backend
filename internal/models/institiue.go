package models

// Institiue represents the "institiue" table with the requested columns.
// Note: Table name is intentionally spelled as requested ("institiue").
type Institiue struct {
	ID             uint   `gorm:"primaryKey"`
	Name           string `gorm:"type:varchar(255);not null"`
	Host           string `gorm:"type:varchar(255)"`
	PrimaryColor   string `gorm:"type:varchar(64)"`
	SecondaryColor string `gorm:"type:varchar(64)"`
	AccentColor    string `gorm:"type:varchar(64)"`
	TextColor      string `gorm:"type:varchar(64)"`
	ThemeName      string `gorm:"type:varchar(100)"`
	CustomJS       string `gorm:"type:text"`
	CustomCSS      string `gorm:"type:text"`
	SSL            bool   `gorm:"not null;default:false"`
	Country        string `gorm:"type:varchar(100)"`
}

// TableName returns the exact table name.
func (Institiue) TableName() string {
	return "institiue"
}







