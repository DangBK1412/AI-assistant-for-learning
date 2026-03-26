package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey;autoIncrement"`
	Username     string    `gorm:"column:username;unique;not null"`
	PasswordHash string    `gorm:"column:password_hash;not null"`
	Fullname     string    `gorm:"column:full_name"`
	Email        string    `gorm:"column:email"`
	Role         string    `gorm:"column:role"` // 'admin', 'teacher', 'student'
	IsActive     bool      `gorm:"column:is_active;default:true"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}
