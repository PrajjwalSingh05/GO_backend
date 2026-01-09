package models

import "time"

// AttendanceSession represents a single attendance-taking event for a classroom.
// Typically one per class/date/subject/period.
type AttendanceSession struct {
	ID          uint      `gorm:"primaryKey"`
	InstituteID uint      `gorm:"not null;index"`

	ClassroomID uint   `gorm:"not null;index"`
	SubjectID   *uint  `gorm:"index"` // nullable for general classroom attendance
	TeacherID   uint   `gorm:"not null;index"` // TeacherProfile.ID of the teacher taking attendance
	Date        time.Time `gorm:"type:date;index"`

	TimeSlotID *uint `gorm:"index"` // optional reference to a TimeSlot
	Status     string `gorm:"size:32;not null;default:'open'"` // open / closed

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (AttendanceSession) TableName() string {
	return "attendance_sessions"
}

// AttendanceEntry records a student's presence for a particular session.
type AttendanceEntry struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	AttendanceSessionID uint `gorm:"not null;index"`
	StudentID           uint `gorm:"not null;index"` // StudentProfile.ID

	Present bool   `gorm:"not null;default:false"`
	Remark  string `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (AttendanceEntry) TableName() string {
	return "attendance_entries"
}

// StaffAttendance keeps daily attendance for staff (teachers, admins, staff).
// It references the users table directly so it can cover any staff-like role.
type StaffAttendance struct {
	ID          uint      `gorm:"primaryKey"`
	InstituteID uint      `gorm:"not null;index"`

	UserID uint `gorm:"not null;index"` // users.id
	RoleID uint `gorm:"not null;index"` // roles.id, to distinguish teacher/admin/staff

	Date       time.Time  `gorm:"type:date;index"`
	CheckInAt  *time.Time `gorm:"type:timestamp"`
	CheckOutAt *time.Time `gorm:"type:timestamp"`

	Status string `gorm:"size:32;not null;default:'present'"` // present / absent / half_day
	Remark string `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (StaffAttendance) TableName() string {
	return "staff_attendance"
}





