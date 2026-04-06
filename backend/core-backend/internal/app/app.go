package app

import (
	"github.com/DangBK1412/backend/core-backend/internal/academic"
	aitask "github.com/DangBK1412/backend/core-backend/internal/ai-task"
	"github.com/DangBK1412/backend/core-backend/internal/auth"
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/feedback"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/report"
)

// AppContainer holds references to all services used in the application
type AppContainer struct {
	AuthService             auth.AuthService
	AcademicService         academic.AcademicService
	ReportService           report.ReportService
	ChatService             chat.ChatService
	LearningResourceService learningresource.ResourceService
	FeedbackService         feedback.FeedbackService
	AITaskService           aitask.AITasksService
}
