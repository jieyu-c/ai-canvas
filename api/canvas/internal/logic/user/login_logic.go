// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"time"

	"github.com/jieyu-c/ai-canvas/api/canvas/internal/svc"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/types"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/utils"
	"github.com/jieyu-c/ai-canvas/biz/user_server/user_server"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	rpcResp, err := l.svcCtx.UserRpcServer.Login(l.ctx, &user_server.LoginRequest{
		Phone:    req.Phone,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}
	if rpcResp.Status != "success" {
		return nil, types.ErrLoginFailed
	}

	// iap
	now := time.Now()
	expireTimeTaken := time.Duration(l.svcCtx.Config.Auth.AccessExpire) * time.Millisecond
	// token过期时间
	tokenExpiredAt := now.Add(expireTimeTaken)

	// 生成token
	token, err := utils.GenerateToken(rpcResp.UserId, l.svcCtx.Config.Auth.AccessSecret, now, tokenExpiredAt)

	if err != nil {
		return nil, types.ErrNetConnectTimeout
	}

	refreshExpireTimeTaken := time.Duration(l.svcCtx.Config.Auth.RefreshTokenExpire) * time.Millisecond
	refreshTokenExpireAt := now.Add(refreshExpireTimeTaken)

	// 生成刷新token
	refreshToken, err := utils.GenerateToken(rpcResp.UserId, l.svcCtx.Config.Auth.RefreshTokenSecret, now, refreshTokenExpireAt)
	if err != nil {
		return nil, types.ErrNetConnectTimeout
	}
	resp = &types.LoginResponse{
		Token:                token,
		ExpireAt:             tokenExpiredAt.UnixMilli(),
		RefreshToken:         refreshToken,
		RefreshTokenExpireAt: refreshTokenExpireAt.UnixMilli(),
	}
	return
}
