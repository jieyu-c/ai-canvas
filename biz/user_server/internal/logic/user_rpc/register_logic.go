package userserverlogic

import (
	"context"

	biz_user "github.com/jieyu-c/ai-canvas/biz/user_server/internal/biz/user"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/types"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/utils"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user_server.RegisterRequest) (*user_server.RegisterResponse, error) {
	phone := in.Phone
	password := in.Password
	userEty, err := l.svcCtx.UserRepo.FindByPhone(l.ctx, phone)
	if err != nil {
		return nil, err
	}
	if userEty != nil {
		return nil, types.ErrUserAlreadyExist
	}

	password = utils.Md5WithSalt(password)

	bizUser := &biz_user.User{
		Phone:    phone,
		Password: password,
		Status:   types.UserStatusActive,
		Username: utils.Md5WithSalt(phone),
	}

	bizUser, err = l.svcCtx.UserRepo.Save(l.ctx, bizUser)
	if err != nil {
		return nil, err
	}

	return &user_server.RegisterResponse{
		UserId: bizUser.Id,
		Status: types.StatusSuccess,
	}, nil
}
