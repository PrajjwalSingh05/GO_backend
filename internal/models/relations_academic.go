package models

import "time"

// ClassroomSubject links a classroom to a subject it teaches.
type ClassroomSubject struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ClassroomID uint `gorm:"not null;index"`
	SubjectID   uint `gorm:"not null;index"`

	PeriodsPerWeek int

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (ClassroomSubject) TableName() string {
	return "classroom_subjects"
}

// TeacherSubject indicates which subjects a teacher can teach.
type TeacherSubject struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	TeacherID uint `gorm:"not null;index"` // TeacherProfile.ID
	SubjectID uint `gorm:"not null;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (TeacherSubject) TableName() string {
	return "teacher_subjects"
}

// ClassroomTeacher links a teacher to a classroom (optionally with a subject).
type ClassroomTeacher struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ClassroomID uint `gorm:"not null;index"`
	TeacherID   uint `gorm:"not null;index"`
	SubjectID   *uint `gorm:"index"` // nullable: class teacher without specific subject

	IsClassTeacher bool `gorm:"not null;default:false"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (ClassroomTeacher) TableName() string {
	return "classroom_teachers"
}

// Enrollment represents a student being enrolled in a classroom for an academic year.
type Enrollment struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ClassroomID uint `gorm:"not null;index"`
	StudentID   uint `gorm:"not null;index"` // StudentProfile.ID

	AcademicYear string `gorm:"size:32;index"`
	Status       string `gorm:"size:32;not null;default:'active'"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Enrollment) TableName() string {
	return "enrollments"
}





