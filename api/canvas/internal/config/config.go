// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Auth struct { // JWT 认证需要的密钥和过期时间配置
		AccessSecret       string
		AccessExpire       int64
		RefreshTokenSecret string
		RefreshTokenExpire int64
	}
	UserRpcServer zrpc.RpcClientConf
}
