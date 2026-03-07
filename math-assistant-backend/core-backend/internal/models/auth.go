package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey"`
	Username     string    `gorm:"unique;not null"`
	PasswordHash string    `gorm:"column:password_hash;not null"`
	Fullname     string    `gorm:"column:full_name"`
	Email        string    `gorm:"unique"`
	Role         string    `gorm:"column:role"` // admin, teacher, student
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}
