package logic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/agent_server/agent_server"
	"github.com/jieyu-c/ai-canvas/biz/agent_server/internal/svc"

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

func (l *PingLogic) Ping(in *agent_server.Request) (*agent_server.Response, error) {
	// todo: add your logic here and delete this line

	return &agent_server.Response{}, nil
}
