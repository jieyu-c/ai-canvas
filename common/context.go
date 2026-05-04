package common

import "context"

type ContextKey string

const (
	UserId = "X-User-Id"
)

func GetUserId(ctx context.Context) int64 {
	userIdValue := ctx.Value(UserId)
	if userIdValue == nil {
		return -1
	}
	return userIdValue.(int64)
}

func SetUserId(ctx context.Context, userId int64) context.Context {
	return context.WithValue(ctx, UserId, userId)
}
