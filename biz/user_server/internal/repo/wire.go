package repo

import (
	"github.com/google/wire"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/config"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo/model"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo/user"
	"github.com/zeromicro/go-zero/core/stores/cache"
)

func ProvideDbConfig(c config.Config) string {
	return c.Datasource
}

func ProvideCacheConf(c config.Config) cache.ClusterConf {
	return c.CacheRedis
}

var RepoSet = wire.NewSet(
	ProvideCacheConf,
	user.NewRepo,
	model.ModelSet,
	ProvideDbConfig,
	wire.Bind(new(user.Repo), new(*user.RepoImpl)),
)
