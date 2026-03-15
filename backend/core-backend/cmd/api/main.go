package main

import (
	"log"

	"github.com/DangBK1412/backend/core-backend/config" // database migrations
	"github.com/DangBK1412/backend/core-backend/internal/academic"
	"github.com/DangBK1412/backend/core-backend/internal/app"
	"github.com/DangBK1412/backend/core-backend/internal/auth"
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/routes"
	"github.com/DangBK1412/backend/core-backend/internal/shared/database" // posgres database
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

func main() {
	db := database.PostgresConnectDB()
	cfg := config.Load()

	// runMigration(db)

	localStorage := storage.NewLocalStorage("./uploads")

	// init repo
	authRepo := auth.NewRepository(db)
	academicRepo := academic.NewRepository(db)
	learningResourceRepo := learningresource.NewRepository(db)
	chatRepo := chat.NewRepository(db)

	// init service
	academicService := academic.NewService(academicRepo)
	authService := auth.NewService(authRepo, academicService)
	learningResourceService := learningresource.NewService(localStorage, learningResourceRepo)
	chatService := chat.NewService(chatRepo, cfg.AiServiceURL)

	// init app container
	app := &app.AppContainer{
		AuthService:             authService,
		AcademicService:         academicService,
		LearningResourceService: learningResourceService,
		ChatService:             chatService,
	}

	// ai service health check before start server
	// ai_err := chat.WaitForAIService(cfg.AiServiceURL, 10)
	// if ai_err != nil {
	// 	fmt.Println(ai_err)
	// 	// os.Exit(1) // crash container for restart
	// }

	// startCron(db)

	r := routes.SetupRouter(app)

	r.Run(":8080")
}

func startCron(db *gorm.DB) {
	c := cron.New()

	_, err := c.AddFunc("@daily", func() {
		log.Println("Running daily cleanup job...")
		database.CleanOldLogs(db, 7)
	})

	if err != nil {
		log.Fatalf("Failed to schedule cleanup job: %v", err)
	}

	c.Start()
}

func runMigration(db *gorm.DB) {
	log.Println("Running database migrations...")
	err := db.AutoMigrate(
		&models.User{},
		&models.Semester{},
		&models.Class{},
		&models.ClassEnrollment{},
		// &models.UserSession{},
		&models.Document{},
		&models.KnowledgeBase{},
		&models.TeacherResource{},
		// &models.ChatSession{},
		// &models.Message{},
		// &models.StudentProgress{},
		// &models.MistakeLog{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed successfully!")
}
