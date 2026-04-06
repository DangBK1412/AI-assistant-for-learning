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
	type chapter struct {
		Name       string
		GradeLevel int
		Topics     []string
	}

	allChapters := []chapter{
		// --- LỚP 6 ---
		{Name: "Chương 1: Số tự nhiên", GradeLevel: 6, Topics: []string{"Tập hợp", "Các phép tính với số tự nhiên", "Lũy thừa với số mũ tự nhiên", "Thứ tự thực hiện phép tính", "Chia hết và chia có dư", "Tính chất chia hết", "Số nguyên tố"}},
		{Name: "Chương 2: Số nguyên", GradeLevel: 6, Topics: []string{"Số nguyên âm và tập hợp số nguyên", "Thứ tự trong tập hợp số nguyên", "Các phép tính với số nguyên", "Quy tắc dấu ngoặc"}},
		{Name: "Chương 3: Hình học trực quan và hình học phẳng", GradeLevel: 6, Topics: []string{"Tam giác đều, Hình vuông, Lục giác đều", "Hình chữ nhật, Hình thoi, Hình bình hành, Hình thang cân", "Chu vi và diện tích các hình"}},
		{Name: "Chương 4: Một số yếu tố thống kê", GradeLevel: 6, Topics: []string{"Thu thập và phân loại dữ liệu", "Biểu diễn dữ liệu bằng bảng", "Biểu đồ tranh", "Biểu đồ cột"}},
		{Name: "Chương 5: Phân số", GradeLevel: 6, Topics: []string{"Khái niệm phân số", "Tính chất cơ bản của phân số", "So sánh phân số", "Các phép tính với phân số", "Hỗn số"}},
		{Name: "Chương 6: Số thập phân", GradeLevel: 6, Topics: []string{"Số thập phân", "Các phép tính với số thập phân", "Làm tròn và ước lượng", "Tỉ số và tỉ số phần trăm"}},
		{Name: "Chương 7: Hình có trục đối xứng, tâm đối xứng", GradeLevel: 6, Topics: []string{"Hình có trục đối xứng", "Hình có tâm đối xứng"}},
		{Name: "Chương 8: Hình học phẳng", GradeLevel: 6, Topics: []string{"Điểm, đường thẳng", "Tia", "Đoạn thẳng. Độ dài đoạn thẳng", "Trung điểm của đoạn thẳng", "Góc"}},
		{Name: "Chương 9: Một số yếu tố xác suất", GradeLevel: 6, Topics: []string{"Kết quả có thể và sự kiện trong trò chơi", "Xác suất thực nghiệm"}},

		// --- LỚP 7 ---
		{Name: "Chương 1: Số hữu tỉ", GradeLevel: 7, Topics: []string{"Tập hợp các số hữu tỉ", "Các phép tính với số hữu tỉ", "Lũy thừa của một số hữu tỉ", "Quy tắc dấu ngoặc và quy tắc chuyển vế"}},
		{Name: "Chương 2: Số thực", GradeLevel: 7, Topics: []string{"Căn bậc hai số học", "Số vô tỉ. Tập hợp số thực", "Giá trị tuyệt đối của một số thực", "Làm tròn số và ước lượng kết quả"}},
		{Name: "Chương 3: Các hình khối trong thực tiễn", GradeLevel: 7, Topics: []string{"Hình lăng trụ đứng tam giác", "Hình lăng trụ đứng tứ giác"}},
		{Name: "Chương 4: Góc và đường thẳng song song", GradeLevel: 7, Topics: []string{"Các góc ở vị trí đặc biệt", "Tia phân giác của một góc", "Hai đường thẳng song song", "Định lí và chứng minh một định lí"}},
		{Name: "Chương 5: Một số yếu tố thống kê", GradeLevel: 7, Topics: []string{"Thu thập và phân loại dữ liệu", "Biểu đồ hình quạt tròn", "Biểu đồ đoạn thẳng"}},
		{Name: "Chương 6: Các đại lượng tỉ lệ", GradeLevel: 7, Topics: []string{"Tỉ lệ thức", "Tính chất của dãy tỉ số bằng nhau", "Đại lượng tỉ lệ thuận", "Đại lượng tỉ lệ nghịch"}},
		{Name: "Chương 7: Biểu thức đại số", GradeLevel: 7, Topics: []string{"Biểu thức số và biểu thức đại số", "Đa thức một biến", "Phép cộng và phép trừ đa thức một biến", "Phép nhân và phép chia đa thức một biến"}},
		{Name: "Chương 8: Tam giác", GradeLevel: 7, Topics: []string{"Tổng các góc trong một tam giác", "Quan hệ giữa cạnh và góc đối diện", "Bất đẳng thức tam giác", "Sự bằng nhau của hai tam giác", "Tam giác cân", "Đường vuông góc và đường xiên", "Các đường đồng quy trong tam giác"}},
		{Name: "Chương 9: Một số yếu tố xác suất", GradeLevel: 7, Topics: []string{"Làm quen với biến cố", "Làm quen với xác suất của biến cố"}},

		// --- LỚP 8 ---
		{Name: "Chương 1: Đa thức", GradeLevel: 8, Topics: []string{"Đơn thức nhiều biến", "Đa thức nhiều biến", "Các phép tính với đa thức nhiều biến", "Hằng đẳng thức đáng nhớ"}},
		{Name: "Chương 2: Các hình khối trong thực tiễn", GradeLevel: 8, Topics: []string{"Hình chóp tam giác đều", "Hình chóp tứ giác đều"}},
		{Name: "Chương 3: Định lí Pythagore. Các loại tứ giác", GradeLevel: 8, Topics: []string{"Định lí Pythagore", "Tứ giác", "Hình thang. Hình thang cân", "Hình bình hành", "Hình chữ nhật", "Hình thoi", "Hình vuông"}},
		{Name: "Chương 4: Một số yếu tố thống kê", GradeLevel: 8, Topics: []string{"Thu thập và phân loại dữ liệu", "Lựa chọn biểu đồ phù hợp", "Phân tích và xử lý dữ liệu"}},
		{Name: "Chương 5: Phân thức đại số", GradeLevel: 8, Topics: []string{"Khái niệm phân thức đại số", "Tính chất cơ bản của phân thức", "Các phép tính với phân thức đại số"}},
		{Name: "Chương 6: Phương trình bậc nhất và hàm số bậc nhất", GradeLevel: 8, Topics: []string{"Phương trình bậc nhất một ẩn", "Giải bài toán bằng cách lập phương trình", "Khái niệm hàm số", "Hàm số bậc nhất", "Đồ thị của hàm số bậc nhất"}},
		{Name: "Chương 7: Định lí Thalès", GradeLevel: 8, Topics: []string{"Định lí Thalès trong tam giác", "Đường trung bình của tam giác", "Tính chất đường phân giác"}},
		{Name: "Chương 8: Hình đồng dạng", GradeLevel: 8, Topics: []string{"Tam giác đồng dạng", "Các trường hợp đồng dạng của tam giác", "Hình đồng dạng phối cảnh"}},
		{Name: "Chương 9: Một số yếu tố xác suất", GradeLevel: 8, Topics: []string{"Cách tính xác suất bằng tỉ số", "Xác suất thực nghiệm và lý thuyết"}},

		// --- LỚP 9 (Đã có trong code của bạn, thêm vào đây để đủ bộ) ---
		{Name: "Chương I: Phương trình và hệ phương trình bậc nhất hai ẩn", GradeLevel: 9, Topics: []string{"Khái niệm phương trình bậc nhất hai ẩn", "Giải hệ hai phương trình bậc nhất hai ẩn", "Giải bài toán bằng cách lập hệ phương trình"}},
		{Name: "Chương II: Phương trình và bất phương trình bậc nhất một ẩn", GradeLevel: 9, Topics: []string{"Bất đẳng thức", "Bất phương trình bậc nhất một ẩn", "Giải bài toán bằng cách lập phương trình bậc nhất một ẩn"}},
		{Name: "Chương III: Căn bậc hai và căn bậc ba", GradeLevel: 9, Topics: []string{"Căn bậc hai và căn thức bậc hai", "Tính chất của căn bậc hai", "Căn bậc ba"}},
		{Name: "Chương IV: Hệ thức lượng trong tam giác vuông", GradeLevel: 9, Topics: []string{"Tỉ số lượng giác của góc nhọn", "Hệ thức giữa cạnh và góc trong tam giác vuông", "Ứng dụng thực tế của tỉ số lượng giác"}},
		{Name: "Chương V: Đường tròn", GradeLevel: 9, Topics: []string{"Khái niệm đường tròn và tính chất đối xứng", "Vị trí tương đối của đường thẳng và đường tròn", "Tiếp tuyến của đường tròn"}},
		{Name: "Chương VI: Hàm số y = ax^2 và Phương trình bậc hai một ẩn", GradeLevel: 9, Topics: []string{"Hàm số y = ax^2 và đồ thị", "Phương trình bậc hai một ẩn", "Định lý Vi-ét và ứng dụng"}},
		{Name: "Chương IX: Đường tròn (tiếp theo)", GradeLevel: 9, Topics: []string{"Góc ở tâm và góc nội tiếp", "Góc tạo bởi tia tiếp tuyến và dây cung", "Tứ giác nội tiếp", "Độ dài đường tròn và diện tích hình tròn"}},
		{Name: "Chương X: Hình trụ - Hình nón - Hình cầu", GradeLevel: 9, Topics: []string{"Hình trụ", "Hình nón", "Hình cầu"}},
	}

	for _, ch := range allChapters {
		// 1. Tạo chương cha (Root)
		parentTopic := models.Topic{
			TopicName:  ch.Name,
			GradeLevel: ch.GradeLevel,
			ParentID:   nil,
		}
		db.Create(&parentTopic)

		// 2. Tạo các chủ đề con
		for _, topicName := range ch.Topics {
			childTopic := models.Topic{
				TopicName:  topicName,
				GradeLevel: ch.GradeLevel,
				ParentID:   &parentTopic.ID,
			}
			db.Create(&childTopic)
		}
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
	// mistakeTypes := []string{"Logic", "Tính toán", "Hổng kiến thức", "Đọc nhầm đề"}
	// for i := 1; i <= 10; i++ {
	// 	db.Create(&models.MistakeLog{
	// 		StudentID:   students[0].ID, // Gán cho học sinh đầu tiên để dễ test dashboard
	// 		ClassID:     class.ID,
	// 		TopicID:     topics[i%len(topics)].ID,
	// 		MistakeType: mistakeTypes[i%len(mistakeTypes)],
	// 	})
	// }

	// --- SEED STUDENT PROGRESS (Tiến độ cho 10 topics của học sinh 1) ---
	// for i, t := range topics {
	// 	db.Create(&models.StudentProgress{
	// 		StudentID:           students[0].ID,
	// 		TopicID:             t.ID,
	// 		MasteryScore:        0.45 + (0.05 * float64(t.ID%10)), // Điểm ảo từ 0.45 -> 0.95
	// 		TotalProblemsSolved: 5 + i,
	// 	})
	// }

	log.Println("Seeding 10 records per table completed successfully!")
}
