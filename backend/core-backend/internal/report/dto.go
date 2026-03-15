package report

import "time"

// TopicReportResponse là DTO trả về cho Frontend
type TopicReportResponse struct {
	TopicID         uint                `json:"topic_id"`
	TopicName       string             `json:"topic_name"`
	GradeLevel      uint                `json:"grade_level"`
	Summary         ReportSummary      `json:"summary"`
	MistakeAnalysis []MistakeStat      `json:"mistake_analysis"`
	StudentProgress []StudentShortInfo `json:"student_progress"` // Danh sách top học sinh yếu/giỏi
	UpdatedAt       time.Time          `json:"updated_at"`
}

type ReportSummary struct {
	TotalStudents  uint     `json:"total_students"`
	AverageMastery float64 `json:"average_mastery"` // Điểm trung bình cả lớp (0-100)
	CompletionRate float64 `json:"completion_rate"` // % học sinh đã hoàn thành bài tập chủ đề này
}

type MistakeStat struct {
	Type       string  `json:"type"`       // Ví dụ: "Tính toán", "Logic", "Kiến thức"
	Count      int     `json:"count"`      // Số lần mắc lỗi
	Percentage float64 `json:"percentage"` // % trên tổng số lỗi của chủ đề
}

type StudentShortInfo struct {
	StudentID    int     `json:"student_id"`
	FullName     string  `json:"full_name"`
	MasteryScore float64 `json:"mastery_score"`
	Status       string  `json:"status"` // "Excellent", "Struggling", "Average"
}

type AIAnalysisDTO struct {
	Answer         string   `json:"answer"`
	TopicID        uint      `json:"topic_id"`
	IsCorrect      bool     `json:"is_correct"`
	DetectedErrors []string `json:"detected_errors"` // ["Sai dấu", "Quên điều kiện"]
	ErrorCategory  string   `json:"error_category"`  // "Calculation" | "Logic" | "Concept"
	ReasoningSteps []string `json:"reasoning_steps"`
}
