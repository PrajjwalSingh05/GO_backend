package db

import (
	"fmt"

	"go_backend/internal/models"
)

// Migrate applies database schema changes.
// It creates / updates the core tables: institiue, roles, users.
func Migrate() error {
	if DB == nil {
		return fmt.Errorf("database not connected")
	}
	return DB.AutoMigrate(
		&models.Institiue{},
		&models.Role{},
		&models.User{},

		// profiles
		&models.TeacherProfile{},
		&models.StudentProfile{},

		// academic structure
		&models.Classroom{},
		&models.Subject{},
		&models.ClassroomSubject{},
		&models.TeacherSubject{},
		&models.ClassroomTeacher{},
		&models.Enrollment{},

		// timetable & attendance
		&models.TimeSlot{},
		&models.Timetable{},
		&models.AttendanceSession{},
		&models.AttendanceEntry{},
		&models.StaffAttendance{},

		// exams & fees
		&models.Exam{},
		&models.ExamPaper{},
		&models.ExamResult{},
		&models.FeePlan{},
		&models.FeeItem{},
		&models.StudentFee{},
	)
}
