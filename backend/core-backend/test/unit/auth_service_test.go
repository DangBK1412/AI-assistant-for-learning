package unit

// import (
// 	"bytes"
// 	"errors"
// 	"strings"
// 	"testing"

// 	"github.com/DangBK1412/backend/core-backend/internal/auth"
// 	"github.com/DangBK1412/backend/core-backend/internal/models"
// 	"github.com/DangBK1412/backend/core-backend/mocks"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/stretchr/testify/mock"
// 	"github.com/xuri/excelize/v2"
// )

// func TestCreateAccount_RoleHierarchy(t *testing.T) {
// 	mockRepo := new(mocks.AuthRepository)
// 	mockAcademic := new(mocks.AcademicService)

// 	svc := auth.NewService(mockRepo, mockAcademic)
// 	tests := []struct {
// 		name        string
// 		creatorRole string
// 		inputRole   string
// 		inputUser   string
// 		wantErr     bool
// 		errMessage  string
// 	}{
// 		{
// 			name:        "Admin tạo Teacher - Thành công",
// 			creatorRole: "admin",
// 			inputRole:   "teacher",
// 			inputUser:   "teacher01",
// 			wantErr:     false,
// 		},
// 		{
// 			name:        "Teacher tạo Student - Thành công",
// 			creatorRole: "teacher",
// 			inputRole:   "student",
// 			inputUser:   "student01",
// 			wantErr:     false,
// 		},
// 		{
// 			name:        "Teacher tạo Admin - Thất bại (Sai cấp bậc)",
// 			creatorRole: "teacher",
// 			inputRole:   "admin",
// 			wantErr:     true,
// 			errMessage:  "Teacher can only create student accounts",
// 		},
// 		{
// 			name:        "Student tạo tài khoản - Thất bại (Không có quyền)",
// 			creatorRole: "student",
// 			inputRole:   "student",
// 			wantErr:     true,
// 			errMessage:  "Student does not have permission to create accounts",
// 		},
// 		{
// 			name:        "Role không hợp lệ - Thất bại",
// 			creatorRole: "admin",
// 			inputRole:   "superman",
// 			wantErr:     true,
// 			errMessage:  "invalid role",
// 		},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			// Reset lại các kỳ vọng của mock cho mỗi case
// 			mockRepo.ExpectedCalls = nil

// 			input := auth.RegisterRequest{
// 				Username: tt.inputUser,
// 				Password: "password123",
// 				Fullname: "Test User",
// 				Email:    "test@example.com",
// 				Role:     tt.inputRole,
// 			}

// 			// Nếu logic service dự kiến sẽ gọi đến Repo (không lỗi phân quyền trước đó)
// 			if !tt.wantErr {
// 				// Thiết lập Mock: Khi gọi CreateUser với bất kỳ User nào, trả về User đó và nil error
// 				mockRepo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
// 					return u.Username == tt.inputUser && u.Role == tt.inputRole
// 				})).Return(&models.User{Username: tt.inputUser}, nil).Once()
// 			}

// 			user, err := svc.CreateAccount(tt.creatorRole, input)

// 			if tt.wantErr {
// 				assert.Error(t, err)
// 				assert.Contains(t, err.Error(), tt.errMessage)
// 				assert.Nil(t, user)
// 			} else {
// 				assert.NoError(t, err)
// 				assert.NotNil(t, user)
// 				assert.Equal(t, tt.inputUser, user.Username)
// 			}

// 			// Kiểm tra xem Repo có được gọi (hoặc không được gọi) đúng như thiết lập không
// 			mockRepo.AssertExpectations(t)
// 		})
// 	}
// }

// func TestProcessBulkToCSV(t *testing.T) {
// 	mockRepo := new(mocks.AuthRepository)
// 	mockAcademic := new(mocks.AcademicService)
// 	svc := auth.NewService(mockRepo, mockAcademic)

// 	t.Run("Thành công - Xử lý toàn bộ danh sách", func(t *testing.T) {
// 		// Mock dữ liệu đầu vào: CSV có 1 header và 1 dòng dữ liệu
// 		csvData := "email\nstudent01@tdtu.edu.vn"
// 		fileReader := strings.NewReader(csvData)
// 		classID := uint(10)

// 		// 1. Mock kiểm tra lớp học
// 		mockAcademic.On("GetClassroomByID", classID).
// 			Return(&models.Class{ID: classID}, nil).Once()

// 		// 2. Mock tạo tài khoản (Hàm CreateAccount sẽ gọi Repo.CreateUser)
// 		// Username lấy từ email -> student01
// 		mockRepo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
// 			return u.Username == "student01" && u.Email == "student01@tdtu.edu.vn"
// 		})).Return(&models.User{ID: 100, Username: "student01"}, nil).Once()

// 		// 3. Mock gán lớp
// 		mockAcademic.On("AssignStudentToClass", uint(100), classID).
// 			Return(nil).Once()

// 		// Act
// 		buf, err := svc.ProcessBulkToCSV(fileReader, classID, "admin")

// 		// Assert
// 		assert.NoError(t, err)
// 		assert.NotNil(t, buf)
// 		assert.Contains(t, buf.String(), "Registration Result") // Check header mới
// 		assert.Contains(t, buf.String(), "Success")             // Check status

// 		mockAcademic.AssertExpectations(t)
// 		mockRepo.AssertExpectations(t)
// 	})

// 	t.Run("Thành công một phần - Dòng 1 ok, dòng 2 lỗi", func(t *testing.T) {
// 		// CSV có 2 sinh viên
// 		csvData := "email\nok@test.com\nfail@test.com"
// 		fileReader := strings.NewReader(csvData)
// 		classID := uint(10)

// 		mockAcademic.On("GetClassroomByID", classID).
// 			Return(&models.Class{ID: classID}, nil).Once()

// 		// Dòng 1: Thành công
// 		mockRepo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
// 			return u.Username == "ok"
// 		})).Return(&models.User{ID: 1, Username: "ok"}, nil).Once()
// 		mockAcademic.On("AssignStudentToClass", uint(1), classID).Return(nil).Once()

// 		// Dòng 2: Lỗi (ví dụ: email đã tồn tại)
// 		mockRepo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
// 			return u.Username == "fail"
// 		})).Return(nil, errors.New("email already exists")).Once()

// 		buf, err := svc.ProcessBulkToCSV(fileReader, classID, "admin")

// 		assert.NoError(t, err)
// 		output := buf.String()
// 		assert.Contains(t, output, "ok@test.com,Success")
// 		assert.Contains(t, output, "fail@test.com,Error: email already exists")
// 	})
// }

// func TestProcessBulkToExcel(t *testing.T) {
// 	mockRepo := new(mocks.AuthRepository)
// 	mockAcademic := new(mocks.AcademicService)
// 	svc := auth.NewService(mockRepo, mockAcademic)

// 	t.Run("Thành công - Xử lý file Excel và kiểm tra nội dung output", func(t *testing.T) {
// 		// --- Bước 1: Tạo file Excel giả lập trong bộ nhớ ---
// 		f := excelize.NewFile()
// 		sheet := "Sheet1"
// 		f.SetCellValue(sheet, "A1", "email")
// 		f.SetCellValue(sheet, "A2", "excel_student@tdtu.edu.vn")

// 		var buf bytes.Buffer
// 		err := f.Write(&buf)
// 		assert.NoError(t, err)

// 		classID := uint(20)
// 		creatorRole := "admin"

// 		// --- Bước 2: Thiết lập Mock ---
// 		// Mock check lớp
// 		mockAcademic.On("GetClassroomByID", classID).
// 			Return(&models.Class{ID: classID}, nil).Once()

// 		// Mock tạo user (username: excel_student)
// 		mockRepo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
// 			return u.Username == "excel_student"
// 		})).Return(&models.User{ID: 88, Username: "excel_student"}, nil).Once()

// 		// Mock gán lớp
// 		mockAcademic.On("AssignStudentToClass", uint(88), classID).
// 			Return(nil).Once()

// 		// --- Bước 3: Thực thi ---
// 		resBuf, err := svc.ProcessBulkToExcel(&buf, classID, creatorRole)

// 		// --- Bước 4: Assert ---
// 		assert.NoError(t, err)
// 		assert.NotNil(t, resBuf)

// 		// Đọc lại file kết quả để verify nội dung
// 		resFile, err := excelize.OpenReader(resBuf)
// 		assert.NoError(t, err)

// 		// Kiểm tra giá trị tại ô B2 (Cột Result của dòng 2)
// 		val, _ := resFile.GetCellValue("Results", "B2")
// 		assert.Equal(t, "Success", val)

// 		mockAcademic.AssertExpectations(t)
// 		mockRepo.AssertExpectations(t)
// 	})
// }
