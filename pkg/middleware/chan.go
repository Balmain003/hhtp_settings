package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

func Chain(midlewares ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for i := len(midlewares) - 1; i >= 0; i-- {
			next = midlewares[i](next)
		}
		return next
	}
}
