package svc

import "github.com/jieyu-c/ai-canvas/biz/model_exec_server/internal/config"

type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}
