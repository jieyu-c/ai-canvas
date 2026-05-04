package model

import (
	"github.com/google/wire"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo/model/user"
)

var ModelSet = wire.NewSet(
	user.ProvideUserModel,
)
