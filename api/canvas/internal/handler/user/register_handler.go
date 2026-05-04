package handler

import (
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/logic/user"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/svc"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/types"
	rest "github.com/jieyu-c/jieyuc-common/types"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
)

func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := user.NewRegisterLogic(r.Context(), svcCtx)
		resp, err := l.Register(&req)
		rest.Response(w, resp, err)

	}
}
