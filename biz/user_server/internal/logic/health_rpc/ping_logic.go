package healthrpclogic

import (
	"context"

	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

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

func (l *PingLogic) Ping(in *user_server.Request) (*user_server.Response, error) {
	// todo: add your logic here and delete this line

	return &user_server.Response{}, nil
}
