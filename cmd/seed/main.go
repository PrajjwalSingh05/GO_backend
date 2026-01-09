package main

import (
	"flag"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"

	"github.com/joho/godotenv"

	"go_backend/internal/db"
	"go_backend/internal/models"
)

func main() {
	dbURL := flag.String("db", "", "Database URL (default: $DATABASE_URL)")
	flag.Parse()

	// Load environment variables from .env if present (non-fatal if missing).
	_ = godotenv.Load()

	database, err := db.Connect(*dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	// Seed institutes
	seeds := []models.Institiue{
		{
			Name:           "Localhost Institute",
			Host:           "localhost",
			PrimaryColor:   "#0f172a",
			SecondaryColor: "#22c55e",
			AccentColor:    "#D3E4FD",
			TextColor:      "#2c3e50",
			ThemeName:      "primary",
			SSL:            false,
			Country:        "IN",
		},
		{
			Name:           "Loopback Institute",
			Host:           "127.0.0.1",
			PrimaryColor:   "#111827",
			SecondaryColor: "#22c55e",
			AccentColor:    "#D3E4FD",
			TextColor:      "#2c3e50",
			ThemeName:      "primary",
			SSL:            false,
			Country:        "IN",
		},
	}

	for _, inst := range seeds {
		var existing models.Institiue
		if err := database.Where("host = ?", inst.Host).First(&existing).Error; err == nil {
			// Already exists, skip.
			log.Printf("institiue with host %q already exists (id=%d), skipping", inst.Host, existing.ID)
			continue
		}

		if err := database.Create(&inst).Error; err != nil {
			log.Fatalf("create institiue %q: %v", inst.Host, err)
		}
		log.Printf("created institiue with host %q (id=%d)", inst.Host, inst.ID)
	}

	// Load all institutes for user seeding.
	var institutes []models.Institiue
	if err := database.Find(&institutes).Error; err != nil {
		log.Fatalf("list institiue: %v", err)
	}

	// Seed roles.
	roleNames := []string{"superadmin", "admin", "teacher", "student", "staff"}
	roleByName := make(map[string]models.Role)
	for _, name := range roleNames {
		var role models.Role
		if err := database.Where("name = ?", name).First(&role).Error; err != nil {
			role = models.Role{Name: name}
			if err := database.Create(&role).Error; err != nil {
				log.Fatalf("create role %q: %v", name, err)
			}
			log.Printf("created role %q (id=%d)", name, role.ID)
		} else {
			log.Printf("role %q already exists (id=%d), skipping", name, role.ID)
		}
		roleByName[name] = role
	}

	// Helper to hash passwords.
	hash := func(pw string) string {
		h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		return string(h)
	}

	// Seed a single global superadmin attached to institute_id = 1.
	{
		var existing models.User
		if err := database.Where("uid = ?", "superadmin").First(&existing).Error; err == nil {
			log.Printf("superadmin user already exists (id=%d), skipping", existing.ID)
		} else {
			superadmin := models.User{
				InstituteID:  1,
				RoleID:       roleByName["superadmin"].ID,
				UID:          "superadmin",
				Email:        "superadmin@example.com",
				Name:         "Super Admin",
				PasswordHash: hash("superadmin123"),
			}
			if err := database.Create(&superadmin).Error; err != nil {
				log.Fatalf("create superadmin user: %v", err)
			}
			log.Printf("created superadmin user (id=%d, institute_id=%d)", superadmin.ID, superadmin.InstituteID)
		}
	}

	// Seed per-institute users: 1 admin, 2 teachers, 4 students, 4 staff for each institute.
	for _, inst := range institutes {
		// Admin user
		adminUID := fmt.Sprintf("admin-%d", inst.ID)
		var existingAdmin models.User
		if err := database.Where("uid = ?", adminUID).First(&existingAdmin).Error; err == nil {
			log.Printf("admin user for institute %d already exists (id=%d), skipping", inst.ID, existingAdmin.ID)
		} else {
			admin := models.User{
				InstituteID:  inst.ID,
				RoleID:       roleByName["admin"].ID,
				UID:          adminUID,
				Email:        fmt.Sprintf("admin+%d@example.com", inst.ID),
				Name:         fmt.Sprintf("%s Admin", inst.Name),
				PasswordHash: hash("admin123"),
			}
			if err := database.Create(&admin).Error; err != nil {
				log.Fatalf("create admin user for institute %d: %v", inst.ID, err)
			}
			log.Printf("created admin user for institute %d (id=%d)", inst.ID, admin.ID)
		}

		// 2 teachers
		for i := 1; i <= 2; i++ {
			uid := fmt.Sprintf("teacher-%d-%d", inst.ID, i)
			var existing models.User
			if err := database.Where("uid = ?", uid).First(&existing).Error; err == nil {
				log.Printf("teacher user %q already exists (id=%d), skipping", uid, existing.ID)
				continue
			}
			teacher := models.User{
				InstituteID:  inst.ID,
				RoleID:       roleByName["teacher"].ID,
				UID:          uid,
				Email:        fmt.Sprintf("teacher%d+%d@example.com", i, inst.ID),
				Name:         fmt.Sprintf("%s Teacher %d", inst.Name, i),
				PasswordHash: hash("teacher123"),
			}
			if err := database.Create(&teacher).Error; err != nil {
				log.Fatalf("create teacher user %q: %v", uid, err)
			}
			log.Printf("created teacher user %q (id=%d)", uid, teacher.ID)
		}

		// 4 students
		for i := 1; i <= 4; i++ {
			uid := fmt.Sprintf("student-%d-%d", inst.ID, i)
			var existing models.User
			if err := database.Where("uid = ?", uid).First(&existing).Error; err == nil {
				log.Printf("student user %q already exists (id=%d), skipping", uid, existing.ID)
				continue
			}
			student := models.User{
				InstituteID:  inst.ID,
				RoleID:       roleByName["student"].ID,
				UID:          uid,
				Email:        fmt.Sprintf("student%d+%d@example.com", i, inst.ID),
				Name:         fmt.Sprintf("%s Student %d", inst.Name, i),
				PasswordHash: hash("student123"),
			}
			if err := database.Create(&student).Error; err != nil {
				log.Fatalf("create student user %q: %v", uid, err)
			}
			log.Printf("created student user %q (id=%d)", uid, student.ID)
		}

		// 4 staff
		for i := 1; i <= 4; i++ {
			uid := fmt.Sprintf("staff-%d-%d", inst.ID, i)
			var existing models.User
			if err := database.Where("uid = ?", uid).First(&existing).Error; err == nil {
				log.Printf("staff user %q already exists (id=%d), skipping", uid, existing.ID)
				continue
			}
			staff := models.User{
				InstituteID:  inst.ID,
				RoleID:       roleByName["staff"].ID,
				UID:          uid,
				Email:        fmt.Sprintf("staff%d+%d@example.com", i, inst.ID),
				Name:         fmt.Sprintf("%s Staff %d", inst.Name, i),
				PasswordHash: hash("staff123"),
			}
			if err := database.Create(&staff).Error; err != nil {
				log.Fatalf("create staff user %q: %v", uid, err)
			}
			log.Printf("created staff user %q (id=%d)", uid, staff.ID)
		}
	}

	// -------------------------------------------------------------------------
	// Seed academic structures (profiles, classrooms, subjects, mappings).
	// -------------------------------------------------------------------------

	const academicYear = "2025-2026"

	for _, inst := range institutes {
		// Teacher profiles
		var teacherUsers []models.User
		if err := database.Where("institute_id = ? AND role_id = ?", inst.ID, roleByName["teacher"].ID).Find(&teacherUsers).Error; err != nil {
			log.Fatalf("list teacher users for institute %d: %v", inst.ID, err)
		}
		var teacherProfiles []models.TeacherProfile
		for _, u := range teacherUsers {
			var tp models.TeacherProfile
			if err := database.Where("user_id = ?", u.ID).First(&tp).Error; err == nil {
				log.Printf("teacher profile for user %d already exists (id=%d), skipping", u.ID, tp.ID)
			} else {
				tp = models.TeacherProfile{
					InstituteID: inst.ID,
					UserID:      u.ID,
					Department:  "General",
					Designation: "Teacher",
				}
				if err := database.Create(&tp).Error; err != nil {
					log.Fatalf("create teacher profile user_id=%d: %v", u.ID, err)
				}
				log.Printf("created teacher profile (id=%d) for user %d", tp.ID, u.ID)
			}
			teacherProfiles = append(teacherProfiles, tp)
		}

		// Student profiles
		var studentUsers []models.User
		if err := database.Where("institute_id = ? AND role_id = ?", inst.ID, roleByName["student"].ID).Find(&studentUsers).Error; err != nil {
			log.Fatalf("list student users for institute %d: %v", inst.ID, err)
		}
		var studentProfiles []models.StudentProfile
		for idx, u := range studentUsers {
			var sp models.StudentProfile
			if err := database.Where("user_id = ?", u.ID).First(&sp).Error; err == nil {
				log.Printf("student profile for user %d already exists (id=%d), skipping", u.ID, sp.ID)
			} else {
				admissionNo := fmt.Sprintf("ADM-%d-%03d", inst.ID, idx+1)
				sp = models.StudentProfile{
					InstituteID:  inst.ID,
					UserID:       u.ID,
					AdmissionNo:  admissionNo,
					GuardianName: "Guardian",
				}
				if err := database.Create(&sp).Error; err != nil {
					log.Fatalf("create student profile user_id=%d: %v", u.ID, err)
				}
				log.Printf("created student profile (id=%d) for user %d", sp.ID, u.ID)
			}
			studentProfiles = append(studentProfiles, sp)
		}

		// Classrooms
		classDefs := []struct {
			Name    string
			Grade   string
			Section string
		}{
			{"Class 1 A", "1", "A"},
			{"Class 2 A", "2", "A"},
			{"Class 3 A", "3", "A"},
		}
		var classrooms []models.Classroom
		for _, def := range classDefs {
			var c models.Classroom
			if err := database.Where("institute_id = ? AND name = ?", inst.ID, def.Name).First(&c).Error; err == nil {
				log.Printf("classroom %q for institute %d already exists (id=%d), skipping", def.Name, inst.ID, c.ID)
			} else {
				c = models.Classroom{
					InstituteID:  inst.ID,
					Name:         def.Name,
					Grade:        def.Grade,
					Section:      def.Section,
					AcademicYear: academicYear,
					Capacity:     40,
				}
				if err := database.Create(&c).Error; err != nil {
					log.Fatalf("create classroom %q for institute %d: %v", def.Name, inst.ID, err)
				}
				log.Printf("created classroom %q for institute %d (id=%d)", def.Name, inst.ID, c.ID)
			}
			classrooms = append(classrooms, c)
		}

		// Subjects
		subjectDefs := []struct {
			Code string
			Name string
		}{
			{"MATH", "Mathematics"},
			{"SCI", "Science"},
			{"ENG", "English"},
			{"HIST", "History"},
		}
		var subjects []models.Subject
		for _, def := range subjectDefs {
			var s models.Subject
			if err := database.Where("institute_id = ? AND code = ?", inst.ID, def.Code).First(&s).Error; err == nil {
				log.Printf("subject %q for institute %d already exists (id=%d), skipping", def.Code, inst.ID, s.ID)
			} else {
				s = models.Subject{
					InstituteID: inst.ID,
					Code:        def.Code,
					Name:        def.Name,
				}
				if err := database.Create(&s).Error; err != nil {
					log.Fatalf("create subject %q for institute %d: %v", def.Code, inst.ID, err)
				}
				log.Printf("created subject %q for institute %d (id=%d)", def.Code, inst.ID, s.ID)
			}
			subjects = append(subjects, s)
		}

		// ClassroomSubjects: link all subjects to all classrooms.
		for _, c := range classrooms {
			for _, s := range subjects {
				var cs models.ClassroomSubject
				if err := database.Where(
					"institute_id = ? AND classroom_id = ? AND subject_id = ?",
					inst.ID, c.ID, s.ID,
				).First(&cs).Error; err == nil {
					continue
				}
				cs = models.ClassroomSubject{
					InstituteID:    inst.ID,
					ClassroomID:    c.ID,
					SubjectID:      s.ID,
					PeriodsPerWeek: 5,
				}
				if err := database.Create(&cs).Error; err != nil {
					log.Fatalf("create classroom_subject for classroom %d subject %d: %v", c.ID, s.ID, err)
				}
			}
		}

		// TeacherSubjects: assign each teacher at least one subject (round-robin).
		if len(teacherProfiles) > 0 && len(subjects) > 0 {
			for i, tp := range teacherProfiles {
				subject := subjects[i%len(subjects)]
				var ts models.TeacherSubject
				if err := database.Where(
					"institute_id = ? AND teacher_id = ? AND subject_id = ?",
					inst.ID, tp.ID, subject.ID,
				).First(&ts).Error; err == nil {
					continue
				}
				ts = models.TeacherSubject{
					InstituteID: inst.ID,
					TeacherID:   tp.ID,
					SubjectID:   subject.ID,
				}
				if err := database.Create(&ts).Error; err != nil {
					log.Fatalf("create teacher_subject teacher %d subject %d: %v", tp.ID, subject.ID, err)
				}
			}
		}

		// ClassroomTeachers: assign a class teacher to each classroom.
		if len(teacherProfiles) > 0 {
			for i, c := range classrooms {
				tp := teacherProfiles[i%len(teacherProfiles)]
				var ct models.ClassroomTeacher
				if err := database.Where(
					"institute_id = ? AND classroom_id = ? AND teacher_id = ? AND subject_id IS NULL",
					inst.ID, c.ID, tp.ID,
				).First(&ct).Error; err == nil {
					continue
				}
				ct = models.ClassroomTeacher{
					InstituteID:    inst.ID,
					ClassroomID:    c.ID,
					TeacherID:      tp.ID,
					IsClassTeacher: true,
				}
				if err := database.Create(&ct).Error; err != nil {
					log.Fatalf("create classroom_teacher classroom %d teacher %d: %v", c.ID, tp.ID, err)
				}
			}
		}

		// Enrollments: distribute students across classrooms.
		if len(classrooms) > 0 {
			for i, sp := range studentProfiles {
				c := classrooms[i%len(classrooms)]
				var enr models.Enrollment
				if err := database.Where(
					"institute_id = ? AND student_id = ? AND academic_year = ?",
					inst.ID, sp.ID, academicYear,
				).First(&enr).Error; err == nil {
					continue
				}
				enr = models.Enrollment{
					InstituteID:  inst.ID,
					ClassroomID:  c.ID,
					StudentID:    sp.ID,
					AcademicYear: academicYear,
					Status:       "active",
				}
				if err := database.Create(&enr).Error; err != nil {
					log.Fatalf("create enrollment student_profile %d classroom %d: %v", sp.ID, c.ID, err)
				}
			}
		}
	}

	fmt.Println("Seeding completed successfully.")
}
