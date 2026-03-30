package database

import (
	"log"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	log.Println("Checking and seeding data...")

	// 1. Seed Users (Kiểm tra nếu chưa có admin thì mới tạo)
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Data already exists, skipping seed.")
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	admin := models.User{
		Username:     "admin",
		PasswordHash: string(hashedPassword),
		Email:        "admin@gmail.com",
		FullName:     "System Admin",
		Role:         "admin",
		IsActive:     true,
	}
	teacher := models.User{
		Username:     "john_doe",
		PasswordHash: string(hashedPassword),
		Email:        "john.doe@gmail.com",
		FullName:     "John Doe",
		Role:         "teacher",
		IsActive:     true,
	}
	student := models.User{
		Username:     "student_an",
		PasswordHash: string(hashedPassword),
		Email:        "student.an@gmail.com",
		FullName:     "Nguyễn Văn An",
		Role:         "student",
		IsActive:     true,
	}

	db.Create(&admin)
	db.Create(&teacher)
	db.Create(&student)

	// 2. Seed Semesters
	semester := models.Semester{
		AcademicYear: "2025-2026",
		Term:         1,
		IsActive:     true,
		StartDate:    time.Now(),
		EndDate:      time.Now().AddDate(0, 5, 0),
	}
	db.Create(&semester)

	// 3. Seed Classes
	class := models.Class{
		ClassName:  "Toán 9A1",
		GradeLevel: 9,
		TeacherID:  &teacher.ID,
		SemesterID: semester.ID,
	}
	db.Create(&class)

	// 4. Enroll Student to Class
	enrollment := models.ClassEnrollment{
		StudentID: student.ID,
		ClassID:   class.ID,
	}
	db.Create(&enrollment)

	log.Println("Seeding completed successfully!")
}
