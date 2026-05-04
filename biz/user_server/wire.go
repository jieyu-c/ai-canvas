//go:build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/config"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/svc"
	"github.com/jieyu-c/ai-canvas/common"
)

func InitServiceContext(c config.Config) *svc.ServiceContext {
	wire.Build(
		svc.NewServiceContext,
		repo.RepoSet,
		common.CommonSet,
	)
	return &svc.ServiceContext{}
}
