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

type InfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoLogic {
	return &InfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InfoLogic) Info() (resp *types.InfoResponse, err error) {
	rpcResp, err := l.svcCtx.UserRpcServer.Info(l.ctx, &user_server.InfoRequest{})
	if err != nil {
		return nil, err
	}
	resp = &types.InfoResponse{
		Phone:    rpcResp.Phone,
		Status:   rpcResp.Status,
		Username: rpcResp.Username,
	}
	return
}
