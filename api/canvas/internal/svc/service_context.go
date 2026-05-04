// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/config"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/middleware"
	"github.com/jieyu-c/ai-canvas/biz/user_server/client/user_rpc"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config        config.Config
	UserRpcServer user_rpc.UserRpc
	Auth          rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:        c,
		UserRpcServer: user_rpc.NewUserRpc(zrpc.MustNewClient(c.UserRpcServer)),
		Auth:          middleware.NewAuthMiddleware(c.Auth.AccessSecret).Handle,
	}
}
