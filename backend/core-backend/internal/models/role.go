package models

// NOTES: this not using for migration!

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleTeacher UserRole = "teacher"
	RoleStudent UserRole = "student"
)

// Helper để convert sang string nếu cần
func (r UserRole) String() string {
	return string(r)
}
