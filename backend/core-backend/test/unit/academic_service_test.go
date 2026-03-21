package unit

// import (
// 	"testing"
// 	"time"

// 	"github.com/DangBK1412/backend/core-backend/internal/academic"
// 	"github.com/DangBK1412/backend/core-backend/internal/models"
// 	"github.com/DangBK1412/backend/core-backend/mocks"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/stretchr/testify/mock"
// )

// func TestCreateSemester_Logic(t *testing.T) {
// 	mockRepo := new(mocks.AcademicRepository)
// 	svc := academic.NewService(mockRepo)

// 	t.Run("Success - Default fill 5 month", func(t *testing.T) {
// 		input := &models.Semester{
// 			Year: "2025-2026",
// 			Term: 1,
// 		}

// 		mockRepo.On("CreateSemester", mock.MatchedBy(func(s *models.Semester) bool {
// 			return !s.StartDate.IsZero() && !s.EndDate.IsZero() && s.Term == 1
// 		})).Return(nil).Once()

// 		err := svc.CreateSemester(input)

// 		assert.NoError(t, err)
// 		// verify logic add 5 month
// 		expectedEnd := input.StartDate.AddDate(0, 5, 0)
// 		assert.Equal(t, expectedEnd, input.EndDate)
// 	})

// 	t.Run("Failed - End date before start date", func(t *testing.T) {
// 		now := time.Now()
// 		input := &models.Semester{
// 			StartDate: now,
// 			EndDate:   now.AddDate(0, 0, -1), // yesterday
// 		}

// 		err := svc.CreateSemester(input)

// 		assert.Error(t, err)
// 		assert.Contains(t, err.Error(), "End date must be after start date")
// 	})
// }

// func TestGetClassroomByID(t *testing.T) {
// 	mockRepo := new(mocks.AcademicRepository)
// 	svc := academic.NewService(mockRepo)

// 	t.Run("Tìm thấy lớp học với ClassName", func(t *testing.T) {
// 		expectedClass := &models.Class{
// 			ID:         1,
// 			ClassName:  "10A1",
// 			GradeLevel: 10,
// 		}
// 		mockRepo.On("GetClassroomByID", uint(1)).Return(expectedClass, nil).Once()

// 		res, err := svc.GetClassroomByID(1)

// 		assert.NoError(t, err)
// 		assert.Equal(t, "10A1", res.ClassName)
// 		assert.Equal(t, 10, res.GradeLevel)
// 	})
// }

// func TestAssignStudentToClass(t *testing.T) {
// 	mockRepo := new(mocks.AcademicRepository)
// 	svc := academic.NewService(mockRepo)

// 	t.Run("Gán sinh viên vào lớp thành công", func(t *testing.T) {
// 		studentID := uint(100)
// 		classID := uint(1)

// 		// Mock call to repo
// 		mockRepo.On("AssignStudentToClass", studentID, classID).Return(nil).Once()

// 		err := svc.AssignStudentToClass(studentID, classID)

// 		assert.NoError(t, err)
// 		mockRepo.AssertExpectations(t)
// 	})
// }
