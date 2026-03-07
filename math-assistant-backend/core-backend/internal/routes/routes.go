package routes

import (
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/academic"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/app"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/auth" // auth handler
	learningresource "github.com/DangBK1412/math-assistant-backend/core-backend/internal/learning-resource"
	. "github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/middleware"
	. "github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/middleware/auth"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(container *app.AppContainer) *gin.Engine {
	router := gin.Default()

	router.Use(RateLimitMiddleware()) // limit to 100 requests per minute per IP

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// group api (versioning)
	api := router.Group("/api/v1")

	// public routes
	registerAuthRoutes(api, container.AuthService)

	// protected routes
	protected := api.Group("/")
	protected.Use(AuthMiddleware())
	{
		registerAcademicRoutes(protected, container.AcademicService)
		// registerChatRoutes(api, container.ChatService)
		registerLearningResourceRoutes(protected, container.LearningResourceService)
	}

	return router
}

func registerAuthRoutes(routeGroup *gin.RouterGroup, service *auth.Service) {
	handler := auth.NewHandler(service)
	auth := routeGroup.Group("/auth")

	auth.POST("/register-students", handler.BulkRegister)
	auth.POST("/login", handler.Login)
	// auth.POST("/reset-password", handler.ResetPassword)

	protected := auth.Group("/")
	protected.Use(AuthMiddleware())
	protected.POST("/update-password", handler.UpdatePassword)

	// register students
	auth.POST("/register-file-excel", handler.BulkRegisterExcel)
	auth.POST("/register-file-csv", handler.BulkRegisterCSV)
}

// TODO fix chat service use app container instead of passing aiURL and db separately
// func registerChatRoutes(register *gin.Engine, svc *chat.Service) {
// 	h := chat.NewMathHandler(svc)
// 	register.POST("/solve", h.Solve)
// 	register.GET("/health", h.HealthCheck)
// }

func registerAcademicRoutes(routeGroup *gin.RouterGroup, service *academic.Service) {
	handler := academic.NewHandler(service)
	academic := routeGroup.Group("/academic")

	academic.GET("/classrooms/:id", handler.GetClassroomByID)
	academic.POST("/classrooms", handler.CreateClassroom)
}

func registerLearningResourceRoutes(routeGroup *gin.RouterGroup, service *learningresource.Service) {
	handler := learningresource.NewHandler(service)
	learningresource := routeGroup.Group("/learning-resources/files")

	learningresource.POST("/uploads", handler.Upload)
	learningresource.GET("/:id/views", handler.View)
	learningresource.GET("/:id/downloads", handler.Download)
	learningresource.DELETE("/:id", handler.Delete)
	learningresource.GET("/", handler.GetFiles)
}
