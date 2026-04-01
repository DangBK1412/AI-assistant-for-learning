package database

import (
	"fmt"
	"log"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	log.Println("Checking and seeding data...")

	// 1. Kiểm tra dữ liệu cũ
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 3 { // Nếu đã có nhiều hơn dữ liệu cơ bản thì dừng
		log.Println("Data already exists, skipping seed.")
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	pw := string(hashedPassword)

	// --- SEED USERS (Admin & Teacher) ---
	admin := models.User{Username: "admin", PasswordHash: pw, Email: "admin@gmail.com", FullName: "System Admin", Role: "admin", IsActive: true}
	teacher := models.User{Username: "john_doe", PasswordHash: pw, Email: "john.doe@gmail.com", FullName: "John Doe", Role: "teacher", IsActive: true}
	db.Create(&admin)
	db.Create(&teacher)

	// --- SEED 10 STUDENTS ---
	var students []models.User
	for i := 1; i <= 10; i++ {
		student := models.User{
			Username:     fmt.Sprintf("student_%d", i),
			PasswordHash: pw,
			Email:        fmt.Sprintf("student%d@gmail.com", i),
			FullName:     fmt.Sprintf("Học Sinh Thứ %d", i),
			Role:         "student",
			IsActive:     true,
		}
		db.Create(&student)
		students = append(students, student)
	}

	// --- SEED SEMESTERS ---
	semester := models.Semester{
		AcademicYear: "2025-2026",
		Term:         1,
		IsActive:     true,
		StartDate:    time.Now(),
		EndDate:      time.Now().AddDate(0, 5, 0),
	}
	db.Create(&semester)

	// --- SEED CLASSES ---
	class := models.Class{
		ClassName:  "Toán 9A1",
		GradeLevel: 9,
		TeacherID:  &teacher.ID,
		SemesterID: semester.ID,
	}
	db.Create(&class)

	// --- SEED ENROLLMENTS (Cho 10 học sinh vào lớp Toán 9A1) ---
	for _, std := range students {
		db.Create(&models.ClassEnrollment{
			StudentID: std.ID,
			ClassID:   class.ID,
		})
	}

	// --- SEED TOPICS (10 Topics toán lớp 9) ---
	var topics []models.Topic
	topicNames := []string{"Căn bậc hai", "Hàm số bậc nhất", "Hệ phương trình", "Phương trình bậc hai", "Đường tròn", "Góc với đường tròn", "Hình trụ - Hình nón", "Đồ thị hàm số", "Tỷ số lượng giác", "Hệ thức lượng"}
	for _, name := range topicNames {
		t := models.Topic{TopicName: name, GradeLevel: 9}
		db.Create(&t)
		topics = append(topics, t)
	}

	// --- SEED QUESTIONS (10 câu hỏi mẫu) ---
	// for i, t := range topics {
	// 	db.Create(&models.Question{
	// 		TopicID:    &t.ID,
	// 		Content:    fmt.Sprintf("Bài tập mẫu về %s: Tính giá trị của biểu thức $x_%d$", t.TopicName, i),
	// 		Difficulty: "medium",
	// 		Solution:   "Lời giải chi tiết sử dụng công thức LaTeX...",
	// 	})
	// }

	// --- SEED DOCUMENTS & CHUNKS (10 tài liệu mẫu) ---
	// for i := 1; i <= 10; i++ {
	// 	doc := models.Document{
	// 		FileName:         fmt.Sprintf("Tai_lieu_chuong_%d.pdf", i),
	// 		FilePath:         fmt.Sprintf("/uploads/docs/chuong_%d.pdf", i),
	// 		UploadedBy:       &teacher.ID,
	// 		ClassID:          &class.ID,
	// 		GradeLevel:       9,
	// 		ProcessingStatus: "completed",
	// 	}
	// 	db.Create(&doc)
	// }

	// --- SEED MISTAKE LOGS (10 bản ghi lỗi cho học sinh đầu tiên) ---
	mistakeTypes := []string{"Logic", "Tính toán", "Hổng kiến thức", "Đọc nhầm đề"}
	for i := 1; i <= 10; i++ {
		db.Create(&models.MistakeLog{
			StudentID:   students[0].ID, // Gán cho học sinh đầu tiên để dễ test dashboard
			ClassID:     class.ID,
			TopicID:     topics[i%len(topics)].ID,
			MistakeType: mistakeTypes[i%len(mistakeTypes)],
		})
	}

	// --- SEED STUDENT PROGRESS (Tiến độ cho 10 topics của học sinh 1) ---
	for i, t := range topics {
		db.Create(&models.StudentProgress{
			StudentID:           students[0].ID,
			TopicID:             t.ID,
			MasteryScore:        0.45 + (0.05 * float64(t.ID%10)), // Điểm ảo từ 0.45 -> 0.95
			TotalProblemsSolved: 5 + i,
		})
	}

	log.Println("Seeding 10 records per table completed successfully!")
}
