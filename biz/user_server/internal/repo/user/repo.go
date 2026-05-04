package user

import (
	"context"

	biz_user "github.com/jieyu-c/ai-canvas/biz/user_server/internal/biz/user"
)

// Repo 用户仓储接口
type Repo interface {
	FindById(context.Context, int64) (*biz_user.User, error)
	FindByPhone(ctx context.Context, phone string) (*biz_user.User, error)
	Save(ctx context.Context, user *biz_user.User) (*biz_user.User, error)
}
