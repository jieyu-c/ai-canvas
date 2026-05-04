package svc

import (
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/config"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo/user"
)

type ServiceContext struct {
	Config   config.Config
	UserRepo user.Repo
}

func NewServiceContext(c config.Config, userRepo user.Repo) *ServiceContext {
	return &ServiceContext{
		Config:   c,
		UserRepo: userRepo,
	}
}
