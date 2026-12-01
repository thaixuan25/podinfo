package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPercentErrorMiddleware(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	cases := []struct{ percent, min, max int }{
		{0, 0, 0},
		{100, 1000, 1000},
		{10, 50, 150},
	}
	for _, c := range cases {
		handler := newPercentErrorMiddleware(c.percent)(ok)
		errors := 0
		for i := 0; i < 1000; i++ {
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, httptest.NewRequest("GET", "/", nil))
			if rr.Code == http.StatusInternalServerError {
				errors++
			}
		}
		if errors < c.min || errors > c.max {
			t.Errorf("percent=%d: got %d errors in 1000 requests, want %d-%d", c.percent, errors, c.min, c.max)
		}
	}
}
