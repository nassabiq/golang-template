package domain

import "time"

type User struct {
	ID        string
	Name      string
	Email     string
	RoleID    string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type UserCreate struct {
	ID       string
	Name     string
	Email    string
	Password string
	RoleID   string
}

type UserUpdate struct {
	ID     string
	Name   *string
	Email  *string
	RoleID *string
}

// UserWithPassword includes password hash for verification
type UserWithPassword struct {
	ID           string
	PasswordHash string
}
