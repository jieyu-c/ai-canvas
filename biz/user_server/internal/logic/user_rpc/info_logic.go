package userserverlogic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/types"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"
	"github.com/jieyu-c/ai-canvas/common"
	"github.com/zeromicro/go-zero/core/logx"
)

type InfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoLogic {
	return &InfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *InfoLogic) Info(in *user_server.InfoRequest) (*user_server.InfoResponse, error) {
	userId := common.GetUserId(l.ctx)
	userId = 1
	if userId == -1 {
		return nil, types.ErrUserIdIsEmpty
	}

	userEty, err := l.svcCtx.UserRepo.FindById(l.ctx, int64(userId))
	if err != nil {
		return nil, err
	}
	if userEty == nil {
		return nil, nil
	}
	return &user_server.InfoResponse{
		Phone:    userEty.Phone,
		Status:   userEty.Status,
		Username: userEty.Username,
	}, nil
}
