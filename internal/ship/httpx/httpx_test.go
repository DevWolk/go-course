package httpx_test

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DevWolk/go-course/internal/ship/fault"
	"github.com/DevWolk/go-course/internal/ship/httpx"
)

func TestErrorsBecomeStatuses(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		err  error
		want int
		body string
	}{
		{fault.New(fault.Invalid, "a"), http.StatusBadRequest, `{"error":"a"}`},
		{fault.New(fault.NotFound, "b"), http.StatusNotFound, `{"error":"b"}`},
		{fmt.Errorf("main_test.go: %w", fault.New(fault.Forbidden, "c")), http.StatusForbidden, `{"error":"main_test.go: c"}`},
		{fault.New(fault.Conflict, "d"), http.StatusConflict, `{"error":"d"}`},
		{fault.New(fault.Unavailable, "e"), http.StatusServiceUnavailable, `{"error":"e"}`},
		{errors.New("disk full"), http.StatusInternalServerError, `{"error":"disk full"}`},
		{httpx.NewError(http.StatusUnprocessableEntity, "f"), http.StatusUnprocessableEntity, `{"error":"f"}`},
		{&httpx.Error{Status: http.StatusPreconditionFailed, Body: map[string]int{"n": 1}}, http.StatusPreconditionFailed, `{"n":1}`},
	} {
		mux := http.NewServeMux()
		httpx.NewAPI(mux, "secret", slog.New(slog.DiscardHandler)).Handle("GET /x", func(*http.Request) (any, error) { return nil, tt.err })

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
		req.Header.Set("X-Course-Token", "secret")

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if got := strings.TrimSpace(rec.Body.String()); rec.Code != tt.want || got != tt.body {
			t.Errorf("%v: %d %s, want %d %s", tt.err, rec.Code, got, tt.want, tt.body)
		}
	}
}
