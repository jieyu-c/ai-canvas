package common

import "github.com/google/wire"

var CommonSet = wire.NewSet(NewMysqlConnBySqlX)
