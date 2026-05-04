package main

import (
	"flag"
	"fmt"

	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/config"
	health_rpcServer "github.com/jieyu-c/ai-canvas/biz/user_server/internal/server/health_rpc"
	user_rpcServer "github.com/jieyu-c/ai-canvas/biz/user_server/internal/server/user_rpc"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/user_server.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := InitServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		user_server.RegisterHealthRpcServer(grpcServer, health_rpcServer.NewHealthRpcServer(ctx))
		user_server.RegisterUserRpcServer(grpcServer, user_rpcServer.NewUserRpcServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
