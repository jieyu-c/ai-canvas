package types

import "errors"

var (
	ErrLoginFailed       = errors.New("login failed")
	ErrNetConnectTimeout = errors.New("Net connect timeout, please try again.")
)
