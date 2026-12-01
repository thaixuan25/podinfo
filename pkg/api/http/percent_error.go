package http

import (
	"math/rand"
	"net/http"
)

// newPercentErrorMiddleware tra ve HTTP 500 cho khoang percent% so request,
// dung de gia lap mot ban loi nhe khi thu nghiem canary.
func newPercentErrorMiddleware(percent int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rand.Intn(100) < percent {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
