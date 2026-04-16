package report

import (
	"time"
)

type TopicReportResponse struct {
	TopicID         uint               `json:"topic_id"`
	TopicName       string             `json:"topic_name"`
	GradeLevel      uint               `json:"grade_level"`
	Summary         ReportSummary      `json:"summary"`
	MistakeAnalysis []MistakeStat      `json:"mistake_analysis"`
	StudentProgress []StudentShortInfo `json:"student_progress"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type ReportSummary struct {
	TotalStudents  uint    `json:"total_students"`
	AverageMastery float64 `json:"average_mastery"`
	CompletionRate float64 `json:"completion_rate"`
}

type MistakeStat struct {
	Type       string  `json:"type"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type StudentShortInfo struct {
	StudentID    int     `json:"student_id"`
	FullName     string  `json:"full_name"`
	MasteryScore float64 `json:"mastery_score"`
	Status       string  `json:"status"` // "Excellent", "Struggling", "Average"
}

type HardestTopicResponse struct {
	TopicID      uint   `json:"topic_id"`
	TopicName    string `json:"topic_name"`
	GradeLevel   uint   `json:"grade_level"`
	ClassName    string `json:"class_name,omitempty"`
	TotalUser    int64  `json:"total_user"`
	TotalMistake int64  `json:"total_mistake"`
	TopMistake   string `json:"top_mistake"`
}

type ProgressData struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

type StudentChartResponse struct {
	SevenDays  []ProgressData `json:"7days"`
	OneMonth   []ProgressData `json:"1month"`
	FiveMonths []ProgressData `json:"5months"`
}
