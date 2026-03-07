package app

import (
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/academic"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/auth"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/chat"
	learningresource "github.com/DangBK1412/math-assistant-backend/core-backend/internal/learning-resource"
)

// AppContainer holds references to all services used in the application
type AppContainer struct {
	AuthService     *auth.Service
	AcademicService *academic.Service
	ChatService     *chat.MathHandler
	LearningResourceService *learningresource.Service
}
