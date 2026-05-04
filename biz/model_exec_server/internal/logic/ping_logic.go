package logic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/model_exec_server"

	"github.com/zeromicro/go-zero/core/logx"
)

type PingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PingLogic {
	return &PingLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PingLogic) Ping(in *model_exec_server.Request) (*model_exec_server.Response, error) {
	// todo: add your logic here and delete this line

	return &model_exec_server.Response{}, nil
}
