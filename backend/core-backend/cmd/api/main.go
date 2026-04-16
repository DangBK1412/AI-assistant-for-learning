package main

import (
	"log"
	"net/url"
	"os"
	"time"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/academic"
	aitask "github.com/DangBK1412/backend/core-backend/internal/ai-task"
	"github.com/DangBK1412/backend/core-backend/internal/app"
	"github.com/DangBK1412/backend/core-backend/internal/auth"
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/feedback"
	learningresource "github.com/DangBK1412/backend/core-backend/internal/learning-resource"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/routes"
	"github.com/DangBK1412/backend/core-backend/internal/shared/database" // posgres database
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/gocelery/gocelery"
	"github.com/gomodule/redigo/redis"
	"gorm.io/gorm"
)

func main() {
	db := database.PostgresConnectDB()
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("Cant load config: %v", err)
	}

	celeryClient, redisPool := initCelery(cfg.RedisURL)
	defer redisPool.Close()

	// close tokenizer on app close
	defer cfg.AI.Tokenizer.Close()

	runMigration(db)

	database.Seed(db)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	localStorage := storage.NewLocalStorage(uploadDir)

	// init repo
	authRepo := auth.NewRepository(db)
	aiTaskRepo := aitask.NewRepository(db)
	academicRepo := academic.NewRepository(db)
	learningResourceRepo := learningresource.NewRepository(db)
	reportRepo := report.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	feedbackRepo := feedback.NewRepository(db)

	chatHub := chat.NewHub()

	// init service
	academicService := academic.NewService(academicRepo)
	authService := auth.NewService(authRepo, academicService)
	learningResourceService := learningresource.NewService(localStorage, learningResourceRepo, celeryClient)
	reportService := report.NewService(reportRepo)
	chatService := chat.NewService(
		chatRepo, reportService, cfg.AiServiceURL,
		cfg.AI, localStorage, cfg.InternalKey, celeryClient, 
		redisPool, chatHub, academicService)
	feedbackService := feedback.NewService(feedbackRepo)
	aiTaskService := aitask.NewService(aiTaskRepo, celeryClient, reportService, chatService)
	chatService.SetConfigProvider(aiTaskService)

	// init app container
	app := &app.AppContainer{
		AuthService:             authService,
		AcademicService:         academicService,
		LearningResourceService: learningResourceService,
		ChatService:             chatService,
		ReportService:           reportService,
		FeedbackService:         feedbackService,
		AITaskService:           aiTaskService,
	}

	r := routes.SetupRouter(app)

	r.Run(":8080")
}

// func startCron(db *gorm.DB) {
// 	c := cron.New()

// 	_, err := c.AddFunc("@daily", func() {
// 		log.Println("Running daily cleanup job...")
// 		database.CleanOldLogs(db, 7)
// 	})

// 	if err != nil {
// 		log.Fatalf("Failed to schedule cleanup job: %v", err)
// 	}

// 	c.Start()
// }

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
		&models.Question{},
	)

	if err != nil {
		log.Printf("Migration error: %v", err)
	} else {
		log.Println("Database migration completed successfully!")
	}
}

// celery worker for background task
func initCelery(redisURL string) (*gocelery.CeleryClient, *redis.Pool) {
	if redisURL == "" {
		redisURL = "redis://redis:6379"
	}

	u, err := url.Parse(redisURL)
	if err != nil {
		log.Fatalf("Invalid Redis URL: %v", err)
	}

	redisAddr := u.Host
	if redisAddr == "" {
		if u.Path != "" {
			redisAddr = u.Path // Trường hợp URL chỉ là "redis:6379"
		} else {
			redisAddr = "redis:6379"
		}
	}

	log.Printf("Connecting to Redis at: %s", redisAddr)

	pool := &redis.Pool{
		MaxIdle:     10,
		IdleTimeout: 240 * time.Second,
		Dial: func() (redis.Conn, error) {
			// Thêm Timeout để tránh treo
			return redis.Dial("tcp", redisAddr, redis.DialConnectTimeout(5*time.Second))
		},
	}

	var conn redis.Conn
	for i := 0; i < 10; i++ {
		conn = pool.Get()
		_, err = conn.Do("PING")
		if err == nil {
			break
		}
		conn.Close()
		log.Printf("Waiting for Redis... (retry %d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to Redis after retries: %v", err)
	}
	defer conn.Close()

	broker := gocelery.NewRedisBroker(pool)
	backend := gocelery.NewRedisBackend(pool)

	client, err := gocelery.NewCeleryClient(broker, backend, 1)
	if err != nil {
		log.Fatalf("Failed to init Celery: %v", err)
	}

	log.Println("Celery client initialized successfully")
	return client, pool
}
