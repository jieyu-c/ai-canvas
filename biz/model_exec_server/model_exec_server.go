package main

import (
	"flag"
	"fmt"

	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/internal/config"
	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/internal/server"
	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/biz/model_exec_server/model_exec_server"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/model_exec_server.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		model_exec_server.RegisterModelExecServerServer(grpcServer, server.NewModelExecServerServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
