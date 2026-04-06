package aitask

import (
	"log"

	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/gocelery/gocelery"
)

type service struct {
	repo          QuestionRepository
	celeryClient  *gocelery.CeleryClient
	reportService report.ReportService
	chatService   chat.ChatService
}

func NewService(
	repo QuestionRepository,
	celeryClient *gocelery.CeleryClient,
	reportService report.ReportService,
	chatService chat.ChatService) AITasksService {
	return &service{
		repo:          repo,
		celeryClient:  celeryClient,
		reportService: reportService,
		chatService:   chatService,
	}
}

func (s *service) GetChatService() chat.ChatService {
	return s.chatService
}

func (s *service) GetReportService() report.ReportService {
	return s.reportService
}

func (s *service) RequestGenerate(topicID uint, difficulty string) error {
	// Tên task phải khớp chính xác với @app.task(name="tasks.generate_math_question") ở Python
	taskName := "tasks.generate_math_question"

	// Đẩy task vào hàng đợi thông qua gocelery
	// Delay nhận các đối số tương ứng với *args của Python
	_, err := s.celeryClient.Delay(taskName, topicID, difficulty)
	if err != nil {
		log.Printf("Failed to push task to Celery: %v", err)
		return err
	}

	log.Printf("Task %s queued for TopicID: %d", taskName, topicID)
	return nil
}

func (s *service) SaveGeneratedQuestion(q *models.Question) error {
	return s.repo.Create(q)
}
