package routes

import (
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/academic"
	"github.com/DangBK1412/backend/core-backend/internal/app"
	"github.com/DangBK1412/backend/core-backend/internal/auth" // auth handler
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/shared/middleware"
	. "github.com/DangBK1412/backend/core-backend/internal/shared/middleware/auth"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(container *app.AppContainer) *gin.Engine {
	router := gin.Default()

	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false

	// Note for cors allowance to be place at top to make it work correctly
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost", "http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(middleware.ErrorHandler())        // log error
	router.Use(middleware.RateLimitMiddleware()) // limit to 100 requests per minute per IP

	// group api (versioning)
	api := router.Group("/api/v1")

	// hybrid route
	registerAuthRoutes(api, container.AuthService)

	// protected routes
	protected := api.Group("/")
	protected.Use(AuthMiddleware())
	{
		registerAcademicRoutes(protected, container.AcademicService)
		registerReportRoutes(protected, container.ReportService)
		registerChatRoutes(protected, container.ChatService)
		registerLearningResourceRoutes(protected, container.LearningResourceService)
	}

	return router
}

func registerAuthRoutes(routeGroup *gin.RouterGroup, service auth.AuthService) {
	handler := auth.NewHandler(service)
	auth := routeGroup.Group("/auth")

	// public route
	auth.POST("/login", handler.Login)
	// auth.POST("/reset-password", handler.ResetPassword)

	protected := auth.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/update-password", handler.UpdatePassword)
		protected.GET("/me", handler.Me)
		protected.POST("/logout", handler.Logout)

		// register students
		protected.POST("/register-file-excel", handler.BulkRegisterExcel)
		protected.POST("/register-file-csv", handler.BulkRegisterCSV)
	}
}

func registerChatRoutes(routeGroup *gin.RouterGroup, svc chat.ChatService) {
	handler := chat.NewHandler(svc)
	// register.GET("/health", h.HealthCheck)
	chat := routeGroup.Group("/chat-sessions")

	chat.POST("", handler.CreateSession)
	chat.POST("/:id", handler.SendMessage)
	chat.POST("/upload-image", handler.UploadImage)
	chat.POST("/solve", handler.SolveMock)
}

func registerAcademicRoutes(routeGroup *gin.RouterGroup, service academic.AcademicService) {
	handler := academic.NewHandler(service)
	academic := routeGroup.Group("/academic")

	academic.GET("/classrooms/:id", handler.GetClassroomByID)
	academic.POST("/classrooms", handler.CreateClassroom)
	academic.POST("/semesters", handler.CreateSemester)
	academic.GET("/students/:id", handler.GetStudentGradeByStudentID)
}

func registerLearningResourceRoutes(routeGroup *gin.RouterGroup, service learningresource.ResourceService) {
	handler := learningresource.NewHandler(service)
	learningresource := routeGroup.Group("/learning-resources")

	learningresource.GET("/files", handler.GetFiles)
	learningresource.POST("/files/uploads", handler.Upload)
	learningresource.GET("/files/:id/views", handler.View)
	learningresource.GET("/files/:id/downloads", handler.Download)
	learningresource.DELETE("/files/:id", handler.Delete)
}

func registerReportRoutes(routeGroup *gin.RouterGroup, service report.ReportService) {
	handler := report.NewHandler(service)
	report := routeGroup.Group("/reports")

	report.GET("/topics/:id", handler.GetTopicReport)
}
