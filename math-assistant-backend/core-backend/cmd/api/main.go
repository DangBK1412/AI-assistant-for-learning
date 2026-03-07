package main

import (
	"fmt"
	"log"

	"github.com/DangBK1412/math-assistant-backend/core-backend/config" // database migrations
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/academic"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/app"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/auth"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/chat"
	learningresource "github.com/DangBK1412/math-assistant-backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/routes"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/database" // posgres database
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/storage"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

func main() {
	db := database.PostgresConnectDB()
	cfg := config.Load()

	localStorage := storage.NewLocalStorage("./uploads")

	// init repo
	authRepo := auth.NewRepository(db)
	academicRepo := academic.NewRepository(db)
	learningResourceRepo := learningresource.NewRepository(db)

	// init service
	academicService := academic.NewService(academicRepo)
	authService := auth.NewService(authRepo, academicService)
	learningResourceService := learningresource.NewService(localStorage, learningResourceRepo)

	// init app container
	app := &app.AppContainer{
		AuthService:             authService,
		AcademicService:         academicService,
		LearningResourceService: learningResourceService,
	}

	// ai service health check before start server
	ai_err := chat.WaitForAIService(cfg.AiServiceURL, 10)
	if ai_err != nil {
		fmt.Println(ai_err)
		// os.Exit(1) // crash container for restart
	}

	startCron(db)

	r := routes.SetupRouter(app)

	r.Run(":8080")
}

func startCron(db *gorm.DB) {
	c := cron.New()

	_, err := c.AddFunc("@daily", func() {
		log.Println("Running daily cleanup job...")
		// database.CleanOldLogs(db, 7)
	})

	if err != nil {
		log.Fatalf("Failed to schedule cleanup job: %v", err)
	}

	c.Start()
}
