package routes_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alok-pandit/scratchpad/src/models"
	"github.com/alok-pandit/scratchpad/src/routes"
	"github.com/labstack/echo/v5"
)

func newAPI() *echo.Echo {
	e := echo.New()
	api := e.Group("/api")
	routes.HelloRouter(api.Group("/hello"))
	routes.HealthRouter(api.Group("/health"))

	return e
}

func request(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}

	rec := httptest.NewRecorder()
	newAPI().ServeHTTP(rec, req)

	return rec
}

func TestHelloRoutes(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		target      string
		body        string
		wantStatus  int
		wantMessage string
	}{
		{name: "path param", method: http.MethodGet, target: "/api/hello/alok", wantStatus: http.StatusOK, wantMessage: "Hello, alok!"},
		{name: "query param", method: http.MethodGet, target: "/api/hello?name=alok", wantStatus: http.StatusOK, wantMessage: "Hello, alok!"},
		{name: "missing name", method: http.MethodGet, target: "/api/hello", wantStatus: http.StatusBadRequest},
		{name: "post", method: http.MethodPost, target: "/api/hello", body: `{"name":"alok"}`, wantStatus: http.StatusOK, wantMessage: "Hello, alok!"},
		{name: "post invalid body", method: http.MethodPost, target: "/api/hello", body: `{oops`, wantStatus: http.StatusBadRequest},
		{name: "unknown route", method: http.MethodGet, target: "/api/unknown", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, tt.method, tt.target, tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantMessage == "" {
				return
			}

			var got models.HelloResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON response %q: %v", rec.Body.String(), err)
			}
			if got.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMessage)
			}
		})
	}
}

func TestHealthRoute(t *testing.T) {
	rec := request(t, http.MethodGet, "/api/health", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got models.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON response %q: %v", rec.Body.String(), err)
	}
	if got.Status != "ok" {
		t.Errorf("status = %q, want %q", got.Status, "ok")
	}
}
