package auth

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/DangBK1412/backend/core-backend/internal/academic"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	middleware "github.com/DangBK1412/backend/core-backend/internal/shared/middleware"
	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	getUserByID(userID uint) (*models.User, error)
	CreateAccount(creatorRole string, input RegisterRequest) (*models.User, error)
	Login(username, password string) (string, error)
	ResetPassword(userID uint, newPassword string) error
	UpdatePassword(userID uint, oldPassword, newPassword string) error
	ProcessBulkToCSV(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error)
	ProcessBulkToExcel(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error)

	GetAllUsers(page, pageSize int) ([]UserResponse, int64, error)
	GetAllTeachers(page, pageSize int) ([]UserResponse, int64, error)
	GetAllStudents(page, pageSize int) ([]UserResponse, int64, error)

	ToggleUserActive(userID uint) error
}

type Service struct {
	repo            AuthRepository
	academicService academic.AcademicService
}

func NewService(repo AuthRepository, academicService academic.AcademicService) *Service {
	return &Service{repo: repo, academicService: academicService}
}

func (s *Service) getUserByID(userID uint) (*models.User, error) {
	return s.repo.GetUserByID(userID)
}

func (s *Service) CreateAccount(creatorRole string, input RegisterRequest) (*models.User, error) {
	validRoles := map[string]bool{
		"admin":   true,
		"teacher": true,
		"student": true,
	}

	if !validRoles[input.Role] {
		return nil, errors.New("invalid role")
	}

	// check role hierarchy
	if creatorRole == "teacher" && input.Role != "student" {
		return nil, errors.New("Teacher can only create student accounts")
	}
	if creatorRole == "student" {
		return nil, errors.New("Student does not have permission to create accounts")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username:     input.Username,
		PasswordHash: string(hashed),
		FullName:     input.Fullname,
		Email:        input.Email,
		Role:         input.Role,
	}
	return s.repo.CreateUser(user)
}

func (s *Service) Login(username, password string) (string, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	if !user.IsActive {
		return "", errors.New("tài khoản của bạn đã bị khóa. Vui lòng liên hệ quản trị viên.")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	token, err := middleware.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", errors.New("failed to generate token")
	}
	return token, nil
}

func (s *Service) ResetPassword(userID uint, newPassword string) error {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	return s.repo.UpdateUser(user)
}

func (s *Service) UpdatePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword))
	if err != nil {
		return errors.New("old password is incorrect")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	return s.repo.UpdateUser(user)
}

// ProcessBulkToCSV takes the original CSV records and
// appends a new column with the registration result for each row
func (s *Service) ProcessBulkToCSV(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error) {
	if creatorRole != "admin" && creatorRole != "teacher" {
		return nil, errors.New("permission denied")
	}

	if _, err := s.academicService.GetClassroomByID(classID); err != nil {
		return nil, fmt.Errorf("classroom validation failed: %v", err)
	}

	records, err := csv.NewReader(file).ReadAll()
	if err != nil || len(records) <= 1 {
		return nil, fmt.Errorf("invalid or empty CSV file")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	var students []*models.User

	for i, row := range records {
		// Bỏ qua header (dòng 0) và kiểm tra dòng phải có ít nhất 2 cột
		if i == 0 || len(row) < 2 {
			continue
		}

		email := strings.TrimSpace(row[0])
		fullname := strings.TrimSpace(row[1])

		if email == "" {
			continue
		}

		students = append(students, &models.User{
			Username:     strings.Split(email, "@")[0],
			Email:        email,
			FullName:     fullname,
			Role:         "student",
			PasswordHash: string(hashed),
			IsActive:     true,
		})
	}

	err = s.repo.WithTransaction(func(tx *gorm.DB) error {
		txAuthRepo := s.repo.NewWithDB(tx)
		if err := txAuthRepo.CreateUsers(students); err != nil {
			return err
		}

		enrollments := make([]models.ClassEnrollment, len(students))
		for i, std := range students {
			enrollments[i] = models.ClassEnrollment{
				StudentID: std.ID,
				ClassID:   classID,
			}
		}
		return s.academicService.AssignStudentsToClassBulkWithTx(tx, enrollments)
	})

	if err != nil {
		return nil, err
	}

	return s.generateResultCSV(records), nil
}

func (s *Service) ProcessBulkToExcel(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error) {
	if creatorRole == "student" {
		return nil, errors.New("permission denied")
	}
	if _, err := s.academicService.GetClassroomByID(classID); err != nil {
		return nil, fmt.Errorf("classroom validation failed: %v", err)
	}

	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil || len(rows) <= 1 {
		return nil, fmt.Errorf("invalid or empty Excel file")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	var students []*models.User

	for i, row := range rows {
		if i == 0 || len(row) < 2 {
			continue
		}

		email := strings.TrimSpace(row[0])
		fullname := strings.TrimSpace(row[1])

		if email == "" {
			continue
		}

		students = append(students, &models.User{
			Username:     strings.Split(email, "@")[0],
			Email:        email,
			FullName:     fullname,
			Role:         "student",
			PasswordHash: string(hashed),
			IsActive:     true,
		})
	}

	err = s.repo.WithTransaction(func(tx *gorm.DB) error {
		txAuthRepo := s.repo.NewWithDB(tx)
		if err := txAuthRepo.CreateUsers(students); err != nil {
			return err
		}

		enrollments := make([]models.ClassEnrollment, len(students))
		for i, std := range students {
			enrollments[i] = models.ClassEnrollment{
				StudentID: std.ID,
				ClassID:   classID,
			}
		}
		return s.academicService.AssignStudentsToClassBulkWithTx(tx, enrollments)
	})

	if err != nil {
		return nil, fmt.Errorf("bulk processing failed: %v", err)
	}

	return s.generateResultExcel(rows)
}

func (s *Service) generateResultCSV(records [][]string) *bytes.Buffer {
	buf := new(bytes.Buffer)
	writer := csv.NewWriter(buf)

	for i, row := range records {
		status := "Success"
		if i == 0 {
			status = "Registration Result"
		}
		writer.Write(append(row, status))
	}

	writer.Flush()
	return buf
}

func (s *Service) generateResultExcel(rows [][]string) (*bytes.Buffer, error) {
	outF := excelize.NewFile()
	defer outF.Close()

	outSheet := "Results"
	outF.SetSheetName("Sheet1", outSheet)
	outF.SetActiveSheet(0)

	headerStyle, _ := outF.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1}, //blue
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	successStyle, _ := outF.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#006100"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#C6EFCE"}, Pattern: 1}, // green
	})

	for i, row := range rows {
		// write data from old rows
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, i+1)
			outF.SetCellValue(outSheet, cell, val)
		}

		// Add status row
		resColIdx := len(row) + 1
		resCell, _ := excelize.CoordinatesToCellName(resColIdx, i+1)

		if i == 0 {
			// define header
			outF.SetCellValue(outSheet, resCell, "Registration Result")
			outF.SetCellStyle(outSheet, resCell, resCell, headerStyle)

			// Apply style for all header
			lastColName, _ := excelize.CoordinatesToCellName(resColIdx, 1)
			outF.SetCellStyle(outSheet, "A1", lastColName, headerStyle)
		} else {
			// define data row
			outF.SetCellValue(outSheet, resCell, "Success")
			outF.SetCellStyle(outSheet, resCell, resCell, successStyle)
		}
	}

	// config auto-fit
	outF.SetColWidth(outSheet, "A", "C", 25)

	return outF.WriteToBuffer()
}

func (s *Service) GetAllUsers(page, pageSize int) ([]UserResponse, int64, error) {
	users, total, err := s.repo.GetUsersByRole("", page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]UserResponse, 0)
	for _, u := range users {
		resp = append(resp, ToUserResponse(u))
	}

	return resp, total, nil
}

func (s *Service) GetAllTeachers(page, pageSize int) ([]UserResponse, int64, error) {
	users, total, err := s.repo.GetUsersByRole("teacher", page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]UserResponse, 0)
	for _, u := range users {
		resp = append(resp, ToUserResponse(u))
	}
	return resp, total, nil
}

func (s *Service) GetAllStudents(page, pageSize int) ([]UserResponse, int64, error) {
	users, total, err := s.repo.GetUsersByRole("student", page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]UserResponse, 0)
	for _, u := range users {
		resp = append(resp, ToUserResponse(u))
	}

	return resp, total, nil
}

func (s *Service) ToggleUserActive(userID uint) error {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return err
	}

	newStatus := !user.IsActive
	return s.repo.ToggleUserStatus(userID, newStatus)
}
