// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"

	"github.com/jieyu-c/ai-canvas/api/canvas/internal/svc"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/types"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.RegisterResponse, err error) {
	rpcResp, err := l.svcCtx.UserRpcServer.Register(l.ctx, &user_server.RegisterRequest{
		Phone:    req.Phone,
		Password: req.Password,
	})
	if err != nil {
		return
	}
	resp = &types.RegisterResponse{
		Status: rpcResp.Status,
		UserId: rpcResp.UserId,
	}
	return
}
