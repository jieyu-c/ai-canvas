package user

import (
	"time"
)

type User struct {
	Id         int64     `json:"id"`          // 用户ID
	Username   string    `json:"username"`    // 用户名
	Password   string    `json:"password"`    // 密码(加密存储)
	Phone      string    `json:"phone"`       // 手机号
	Status     int64     `json:"status"`      // 状态 1-正常 0-禁用
	CreateTime time.Time `json:"create_time"` // 创建时间
	UpdateTime time.Time `json:"update_time"` // 更新时间
}
