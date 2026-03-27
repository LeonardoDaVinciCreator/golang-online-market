// internal/models/user.go
package models

import (
	"time"
)

type Role struct {
	ID   int32
	Name string
}

type User struct {
	ID        int32     `json:"id"`
	Login     string    `json:"login"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Image     *string   `json:"image" swaggertype:"string,nullable"`
	Password  string    `json:"password_hash"`
	RoleID    *int32    `json:"role_id" swaggertype:"integer,nullable"`
	CreatedAt time.Time `json:"created_at"`
}
