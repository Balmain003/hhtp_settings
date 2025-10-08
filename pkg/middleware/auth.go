package middleware

import (
	"context"
	"godemo/config"
	"godemo/pkg/jwt"
	"net/http"
	"strings"
)

type key string

const (
	ContextEmailKey key = "ContextEmailKey"
)

func wruteUnauthed(w http.ResponseWriter) {
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
}
func IsAuthed(next http.Handler, config *config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authed := r.Header.Get("Authorization")
		if !strings.HasPrefix(authed, "Bearer") {
			wruteUnauthed(w)
			return
		}
		tokenHeader := strings.TrimPrefix(authed, "Bearer ")
		IsValid, data := jwt.NewJwt(config.Auth.Secret).Parse(tokenHeader)
		if !IsValid {
			wruteUnauthed(w)
			return
		}
		ctx := context.WithValue(r.Context(), ContextEmailKey, data.Email)
		req := r.WithContext(ctx)
		next.ServeHTTP(w, req)
	})
}
