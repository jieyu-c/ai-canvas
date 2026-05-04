package handler

import (
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/logic/user"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/svc"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/types"
	rest "github.com/jieyu-c/jieyuc-common/types"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
)

func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := user.NewLoginLogic(r.Context(), svcCtx)
		resp, err := l.Login(&req)
		rest.Response(w, resp, err)

	}
}
