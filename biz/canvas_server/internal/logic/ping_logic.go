package logic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/canvas_server/canvas_server"
	"github.com/jieyu-c/ai-canvas/biz/canvas_server/internal/svc"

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

func (l *PingLogic) Ping(in *canvas_server.Request) (*canvas_server.Response, error) {
	// todo: add your logic here and delete this line

	return &canvas_server.Response{}, nil
}
