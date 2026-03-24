package main

import (
	"log"
	"os"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/academic"
	"github.com/DangBK1412/backend/core-backend/internal/app"
	"github.com/DangBK1412/backend/core-backend/internal/auth"
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/routes"
	"github.com/DangBK1412/backend/core-backend/internal/shared/database" // posgres database
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

func main() {
	db := database.PostgresConnectDB()
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("Cant load config: %v", err)
	}

	// close tokenizer on app close
	defer cfg.AI.Tokenizer.Close()

	runMigration(db)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	localStorage := storage.NewLocalStorage(uploadDir)

	// init repo
	authRepo := auth.NewRepository(db)
	academicRepo := academic.NewRepository(db)
	learningResourceRepo := learningresource.NewRepository(db)
	reportRepo := report.NewRepository(db)
	chatRepo := chat.NewRepository(db)

	// init service
	academicService := academic.NewService(academicRepo)
	authService := auth.NewService(authRepo, academicService)
	learningResourceService := learningresource.NewService(localStorage, learningResourceRepo)
	reportService := report.NewService(reportRepo)
	chatService := chat.NewService(chatRepo, reportService, cfg.AiServiceURL, cfg.AI, localStorage)

	// init app container
	app := &app.AppContainer{
		AuthService:             authService,
		AcademicService:         academicService,
		LearningResourceService: learningResourceService,
		ChatService:             chatService,
		ReportService:           reportService,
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
		&models.ChatSession{},
		&models.Message{},
		&models.MistakeLog{},
	)

	if err != nil {
		log.Printf("Migration error: %v", err)
	} else {
		log.Println("Database migration completed successfully!")
	}
}
