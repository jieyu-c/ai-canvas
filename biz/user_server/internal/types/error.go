package types

import "errors"

var (
	ErrPasswordNotCorrect = errors.New("password not correct")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExist   = errors.New("user already exist")
	ErrUserNotActive      = errors.New("user not active")
	ErrUserIdIsEmpty      = errors.New("user id is empty")
)
