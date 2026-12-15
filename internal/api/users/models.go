package users

import (
	"time"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	UserName string `json:"username" required:"true"`
	Email    string `json:"email" required:"true"`
	Password string `json:"password" required:"true"`
	Role     string `json:"role"`
}

type GetUserByIDRequest struct {
	ID string `json:"id" required:"true"`
}

type DeleteUserByIDRequest struct {
	ID string `json:"id" required:"true"`
}

type PatchUserRequest struct {
	UserName string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserListResponse struct {
	Items []UserResponse `json:"items"`
	Total int64          `json:"total"`
	Limit int            `json:"limit"`
	Skip  int            `json:"skip"`
}