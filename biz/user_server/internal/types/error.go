package errors

import "errors"

var (
	ErrPasswordNotCorrect = errors.New("password not correct")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExist   = errors.New("user already exist")
)
