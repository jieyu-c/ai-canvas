package handler

import (
	"net/http"

	"github.com/jieyu-c/ai-canvas/api/canvas/internal/logic/user"
	"github.com/jieyu-c/ai-canvas/api/canvas/internal/svc"
	rest "github.com/jieyu-c/jieyuc-common/types"
)

func InfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		l := user.NewInfoLogic(r.Context(), svcCtx)
		resp, err := l.Info()
		rest.Response(w, resp, err)

	}
}
