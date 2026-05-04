package userrpclogic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/types"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/utils"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Login 登录逻辑， 但是实际上知识验证是有符合登录条件，发放token不在rpc逻辑层校验，在Http层进行校验
func (l *LoginLogic) Login(in *user_server.LoginRequest) (*user_server.LoginResponse, error) {
	phone := in.Phone
	password := in.Password
	userEty, err := l.svcCtx.UserRepo.FindByPhone(l.ctx, phone)
	if err != nil {
		return nil, err
	}
	// 判断用户是否存在
	if userEty == nil {
		return &user_server.LoginResponse{Status: types.StatusFailed}, types.ErrUserNotFound
	}
	// 判断用户是否可以登录
	if userEty.Status != types.UserStatusActive {
		return nil, types.ErrUserNotActive
	}
	// 判断密码
	if userEty.Password != utils.Md5WithSalt(password) {
		return nil, types.ErrPasswordNotCorrect
	}

	return &user_server.LoginResponse{Status: types.StatusSuccess, UserId: userEty.Id}, nil
}
