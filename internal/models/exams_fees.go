package models

import "time"

// TimeSlot represents a generic period in the school day.
type TimeSlot struct {
	ID          uint   `gorm:"primaryKey"`
	InstituteID uint   `gorm:"not null;index"`
	Name        string `gorm:"size:64;not null"`
	StartTime   string `gorm:"size:16"` // store as HH:MM, simple for now
	EndTime     string `gorm:"size:16"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (TimeSlot) TableName() string {
	return "time_slots"
}

// Timetable represents a single timetable entry for a classroom.
type Timetable struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ClassroomID uint `gorm:"not null;index"`
	DayOfWeek   int  `gorm:"not null"` // 1-7
	TimeSlotID  uint `gorm:"not null;index"`
	SubjectID   uint `gorm:"not null;index"`
	TeacherID   uint `gorm:"not null;index"` // TeacherProfile.ID

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Timetable) TableName() string {
	return "timetables"
}

// Exam represents an exam event (e.g. Midterm 1).
type Exam struct {
	ID          uint      `gorm:"primaryKey"`
	InstituteID uint      `gorm:"not null;index"`
	Name        string    `gorm:"size:128;not null"`
	AcademicYear string   `gorm:"size:32;index"`
	StartDate   time.Time `gorm:"type:date"`
	EndDate     time.Time `gorm:"type:date"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Exam) TableName() string {
	return "exams"
}

// ExamPaper is a subject-level paper for a classroom within an exam.
type ExamPaper struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ExamID      uint  `gorm:"not null;index"`
	ClassroomID uint  `gorm:"not null;index"`
	SubjectID   uint  `gorm:"not null;index"`
	MaxMarks    int   `gorm:"not null"`
	ExamDate    time.Time `gorm:"type:date"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (ExamPaper) TableName() string {
	return "exam_papers"
}

// ExamResult stores marks for a student on a specific exam paper.
type ExamResult struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	ExamPaperID uint `gorm:"not null;index"`
	StudentID   uint `gorm:"not null;index"` // StudentProfile.ID

	MarksObtained float64 `gorm:"not null"`
	Grade         string  `gorm:"size:16"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (ExamResult) TableName() string {
	return "exam_results"
}

// FeePlan is a logical plan for a set of fee items.
type FeePlan struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	Name         string `gorm:"size:128;not null"`
	AcademicYear string `gorm:"size:32;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (FeePlan) TableName() string {
	return "fee_plans"
}

// FeeItem is a component line in a FeePlan.
type FeeItem struct {
	ID        uint `gorm:"primaryKey"`
	FeePlanID uint `gorm:"not null;index"`

	Label  string  `gorm:"size:128;not null"`
	Amount float64 `gorm:"not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (FeeItem) TableName() string {
	return "fee_items"
}

// StudentFee represents fees assigned to a student against a plan.
type StudentFee struct {
	ID          uint `gorm:"primaryKey"`
	InstituteID uint `gorm:"not null;index"`

	StudentID  uint `gorm:"not null;index"` // StudentProfile.ID
	FeePlanID  uint `gorm:"not null;index"`
	TotalAmount  float64 `gorm:"not null"`
	AmountPaid   float64 `gorm:"not null;default:0"`
	Status       string  `gorm:"size:32;not null;default:'unpaid'"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (StudentFee) TableName() string {
	return "student_fees"
}





