package database

import (
	"log"
	"time"

	"gorm.io/gorm"
)
// curently unused

// remove old log entries from uni_logs table older than specified days
func CleanOldLogs(db *gorm.DB, days int) {
	cutoff := time.Now().AddDate(0, 0, -days)

	result := db.Exec("DELETE FROM uni_logs WHERE created_at < ?", cutoff)

	if result.Error != nil {
		log.Printf("Error cleaning log: %v", result.Error)
	}else{
		log.Printf("Cleaned %d old log entries from uni_logs", result.RowsAffected)
	}
}