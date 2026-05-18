package routes

import (
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/academic"
	aitask "github.com/DangBK1412/backend/core-backend/internal/ai-task"
	"github.com/DangBK1412/backend/core-backend/internal/app"
	"github.com/DangBK1412/backend/core-backend/internal/auth" // auth handler
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/feedback"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	. "github.com/DangBK1412/backend/core-backend/internal/shared/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(container *app.AppContainer) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.SetTrustedProxies(nil)

	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP"})
	})

	// Note for cors allowance to be place at top to make it work correctly
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost", "http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(ErrorHandler())        // log error
	router.Use(RateLimitMiddleware()) // limit to 100 requests per minute per IP

	// group api (versioning)
	api := router.Group("/api/v1") // maybe change to use struct instead of hardcode

	// hybrid route
	registerAuthRoutes(api, container.AuthService)
	registerAITaskRoutes(api, container.AITaskService)

	// protected routes
	protected := api.Group("/")
	protected.Use(AuthMiddleware())
	{
		registerAcademicRoutes(protected, container.AcademicService)
		registerReportRoutes(protected, container.ReportService)
		registerChatRoutes(protected, container.ChatService)
		registerLearningResourceRoutes(protected, container.LearningResourceService)

		registerFeedbackRoutes(protected, container.FeedbackService)
	}

	return router
}

func registerAuthRoutes(routeGroup *gin.RouterGroup, service auth.AuthService) {
	handler := auth.NewHandler(service)
	auth := routeGroup.Group("/auth")
	user := routeGroup.Group("/users")

	// public
	auth.POST("/login", handler.Login)

	// user
	auth_protected := auth.Group("/")
	auth_protected.Use(AuthMiddleware())
	{
		auth_protected.POST("/update-password", handler.UpdatePassword)
		auth_protected.GET("/me", handler.Me)
		auth_protected.POST("/logout", handler.Logout)
	}

	// admin/teacher management
	user_protected := user.Group("/")
	user_protected.Use(AuthMiddleware())
	{

		user_protected.GET("", RoleMiddleware(models.RoleAdmin), handler.GetAllUsers)
		user_protected.GET("/teachers", RoleMiddleware(models.RoleAdmin), handler.GetAllTeachers)
		user_protected.PATCH("/:id/toggle-active", RoleMiddleware(models.RoleAdmin), handler.ToggleUserActive)
		user_protected.POST("/reset-password", RoleMiddleware(models.RoleAdmin), handler.ResetPassword)

		// register student
		studentManager := user_protected.Group("/")
		studentManager.Use(RoleMiddleware(models.RoleAdmin, models.RoleTeacher))
		{
			studentManager.GET("/students", handler.GetAllStudents)
			studentManager.POST("/register-file-excel", handler.BulkRegisterExcel)
			studentManager.POST("/register-file-csv", handler.BulkRegisterCSV)
		}
	}
}

func registerChatRoutes(routeGroup *gin.RouterGroup, svc chat.ChatService) {
	handler := chat.NewHandler(svc)

	chatGroup := routeGroup.Group("/chat-sessions")

	chatGroup.GET("/students/:student_id/sessions", handler.GetSessionsHandler)
	chatGroup.Use(AuthMiddleware())

	{
		chatGroup.GET("", handler.GetSessionsHandler)

		chatGroup.POST("", handler.CreateSession)

		chatGroup.POST("/:session_id/messages", handler.SendMessage)

		chatGroup.GET("/:session_id/messages", handler.GetChatHistoryHandler)

		chatGroup.POST("/upload-image", handler.UploadImage)
	}

	// admin := chatGroup.Use(RoleMiddleware("admin", "teacher"))
	// {
	// 	admin.GET("/students/:student_id/sessions", handler.GetSessionsHandler)
	// }
}

func registerAcademicRoutes(routeGroup *gin.RouterGroup, service academic.AcademicService) {
	handler := academic.NewHandler(service)
	academic := routeGroup.Group("/academic")

	academic.GET("/semesters/active-semester", handler.GetCurrentSemester)
	academic.GET("/students/:id", handler.GetStudentGradeByStudentID)
	academic.GET("/students/:id/info", handler.GetStudentAcademicInfo)

	academic_protected := academic.Group("/")
	academic_protected.Use(
		AuthMiddleware(),
		RoleMiddleware(models.RoleTeacher, models.RoleAdmin))
	{
		academic_protected.GET("/classrooms/:id", handler.GetClassroomByID)
		academic_protected.POST("/classrooms", handler.CreateClassroom)
		academic_protected.GET("/classrooms", handler.GetMyClasses)
		academic_protected.GET("/classrooms/:id/students", handler.GetStudentsInClass)

		academic_protected.POST("/semesters", handler.CreateSemester)
	}
}

func registerLearningResourceRoutes(routeGroup *gin.RouterGroup, service learningresource.ResourceService) {
	handler := learningresource.NewHandler(service)
	learningresource := routeGroup.Group("/learning-resources")

	learning_rsc_protected := learningresource.Group("/")
	learning_rsc_protected.Use(
		AuthMiddleware(),
		RoleMiddleware(models.RoleAdmin, models.RoleTeacher))
	{
		learning_rsc_protected.GET("/files", handler.GetFiles)
		learning_rsc_protected.POST("/files/uploads", handler.Upload)
		learning_rsc_protected.GET("/files/:id/downloads", handler.Download)
		learning_rsc_protected.GET("/files/:id/views", handler.View)
		learning_rsc_protected.DELETE("/files/:id", handler.Delete)
		learning_rsc_protected.GET("/files/:id/status", handler.GetStatus)
	}

}

func registerAITaskRoutes(routeGroup *gin.RouterGroup, service aitask.AITasksService) {
	handler := aitask.NewHandler(service)
	ai := routeGroup.Group("/ai")

	ai.GET("/topic-context/:id", handler.GetTopicContext)
	ai.POST("/callback-save", handler.AICallbackSave)
	ai.GET("/config", handler.GetConfig)

	ai_protected := ai.Group("/")
	ai_protected.Use(
		AuthMiddleware(),
		RoleMiddleware(models.RoleAdmin, models.RoleTeacher),
	)
	{
		ai_protected.POST("/trigger-generate", handler.TriggerGenerate)
		ai_protected.POST("/class-config", handler.UpdateClassConfig)
	}
}

func registerReportRoutes(routeGroup *gin.RouterGroup, service report.ReportService) {
	handler := report.NewHandler(service)
	report := routeGroup.Group("/reports")

	report_protected := report.Group("/")
	report_protected.Use(
		RoleMiddleware(models.RoleAdmin, models.RoleTeacher),
	)
	{
		report_protected.GET("/topics/:id", handler.GetTopicReport)
		report_protected.GET("/hardest-topics", handler.GetHardestTopics)
		report_protected.GET("/students/:student_id/chart", handler.GetStudentChart)
	}
}

func registerFeedbackRoutes(routeGroup *gin.RouterGroup, service feedback.FeedbackService) {
	handler := feedback.NewHandler(service)
	fb := routeGroup.Group("/feedbacks")
	{
		fb.POST("", handler.SubmitFeedback)

		admin := fb.Group("")
		admin.Use(RoleMiddleware(models.RoleAdmin))
		{
			admin.GET("", handler.GetAllFeedbacks)
			admin.GET("/:id", handler.GetFeedback)
			admin.PATCH("/:id/review", handler.ReviewFeedback)
		}
	}

	msgFeedbacks := routeGroup.Group("/messages/:id/feedbacks")
	msgFeedbacks.Use(RoleMiddleware(models.RoleAdmin))
	{
		msgFeedbacks.GET("", handler.GetMessageFeedbacks)
	}
}
