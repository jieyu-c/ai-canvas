package common

import "github.com/zeromicro/go-zero/core/stores/sqlx"

func NewMysqlConnBySqlX(datasource string) sqlx.SqlConn {
	return sqlx.NewMysql(datasource)
}
