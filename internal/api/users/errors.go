package users

import "errors"

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidRole      = errors.New("invalid role")
	ErrDuplicateUser    = errors.New("user already exists")
	ErrNothingToUpdate  = errors.New("nothing to update")
)