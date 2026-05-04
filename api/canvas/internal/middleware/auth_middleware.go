// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package middleware

import (
	"net/http"
	"strings"

	"github.com/jieyu-c/ai-canvas/api/canvas/internal/utils"
	"github.com/jieyu-c/ai-canvas/common"
)

const authPrefix = "Bearer "

type AuthMiddleware struct {
	secret string
}

func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{
		secret: secret,
	}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		headers := r.Header
		auth := headers.Get("Authorization")
		if !strings.HasPrefix(auth, authPrefix) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		token := auth[len(authPrefix):]
		claim, err := utils.ParseToken(token, m.secret)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		userId := claim.UserId
		ctx := common.SetUserId(r.Context(), userId)
		next(w, r.WithContext(ctx))
	}
}
