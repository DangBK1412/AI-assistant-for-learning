package auth

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/academic"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/middleware/auth"
	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
)

// for unit test
type AuthService interface {
	getUserByID(userID uint) (*models.User, error)
	CreateAccount(creatorRole string, input RegisterRequest) (*models.User, error)
	BulkCreateStudents(creatorRole string, req BulkRegisterRequest) error
	Login(username, password string) (string, error)
	ResetPassword(userID uint, newPassword string) error
	UpdatePassword(userID uint, oldPassword, newPassword string) error
	ProcessBulkToCSV(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error)
	ProcessBulkToExcel(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error)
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

	// Hash mật khẩu
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username:     input.Username,
		PasswordHash: string(hashed),
		Fullname:     input.Fullname,
		Email:        input.Email,
		Role:         input.Role,
	}
	return s.repo.CreateUser(user)
}

func (s *Service) BulkCreateStudents(creatorRole string, req BulkRegisterRequest) error {
	if creatorRole == "student" {
		return errors.New("permission denied")
	}

	_, err := s.academicService.GetClassroomByID(req.ClassID)
	if err != nil {
		return fmt.Errorf("classroom validation failed: %v", err)
	}

	var users []models.User

	for _, item := range req.Students {

		hashed, err := bcrypt.GenerateFromPassword(
			[]byte(item.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return err
		}

		users = append(users, models.User{
			Username:     item.Username,
			PasswordHash: string(hashed),
			Fullname:     item.Fullname,
			Email:        item.Email,
			Role:         "student", // fixed
		})
	}

	return s.repo.CreateUsers(users)
}

func (s *Service) Login(username, password string) (string, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	// So khớp mật khẩu
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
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

	// So khớp mật khẩu cũ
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

	_, err := s.academicService.GetClassroomByID(uint(classID))
	if err != nil {
		return nil, fmt.Errorf("classroom validation failed: %v", err)
	}

	buf := new(bytes.Buffer)
	writer := csv.NewWriter(buf)

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()

	if err != nil {
		return nil, fmt.Errorf("failed to read CSV file: %v", err)
	}

	for i, row := range records {
		if i == 0 {
			newHeader := append(row, "Registration Result")
			writer.Write(newHeader)
			continue
		}

		if len(row) == 0 || (len(row) == 1 && row[0] == "") {
			continue
		}

		email := row[0]
		username := strings.Split(email, "@")[0]

		input := RegisterRequest{
			Username: username,
			Password: "123456", // default password
			Email:    email,
			Fullname: username,
			Role:     "student",
		}

		student, err := s.CreateAccount(creatorRole, input)

		resultStatus := "Success"
		if err != nil {
			resultStatus = "Error: " + err.Error()
		} else {
			// Assign if student != nil
			s.academicService.AssignStudentToClass(student.ID, classID)
		}

		newRow := append(row, resultStatus)
		writer.Write(newRow)
	}

	writer.Flush()
	return buf, writer.Error()
}

func (s *Service) ProcessBulkToExcel(file io.Reader, classID uint, creatorRole string) (*bytes.Buffer, error) {
	_, err := s.academicService.GetClassroomByID(uint(classID))
	if err != nil {
		return nil, fmt.Errorf("classroom validation failed: %v", err)
	}

	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, err
	}

	outF := excelize.NewFile()
	defer outF.Close()
	outSheet := "Results"
	outF.SetSheetName("Sheet1", outSheet)

	for i, row := range rows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, i+1)
			outF.SetCellValue(outSheet, cell, val)
		}

		// result column = last column + 1
		resColIdx := len(row) + 1
		resCell, _ := excelize.CoordinatesToCellName(resColIdx, i+1)

		if i == 0 {
			outF.SetCellValue(outSheet, resCell, "Registration Result")
			continue
		}

		email := row[0]
		username := strings.Split(email, "@")[0]
		student, err := s.CreateAccount(creatorRole, RegisterRequest{
			Username: username,
			Email:    email,
			Password: "123456",
			Role:     "student",
		})

		resultStatus := "Success"
		if err != nil {
			resultStatus = "Error: " + err.Error()
		} else {
			s.academicService.AssignStudentToClass(student.ID, classID)
		}

		outF.SetCellValue(outSheet, resCell, resultStatus)
	}

	// Export to buffer
	return outF.WriteToBuffer()
}
