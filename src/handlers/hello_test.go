package handlers_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alok-pandit/scratchpad/src/handlers"
	"github.com/alok-pandit/scratchpad/src/models"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/echotest"
)

func decodeHello(t *testing.T, body []byte) models.HelloResponse {
	t.Helper()

	var got models.HelloResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("invalid JSON response %q: %v", body, err)
	}

	return got
}

func TestGetHello(t *testing.T) {
	tests := []struct {
		name  string
		param string
		want  string
	}{
		{name: "simple", param: "alok", want: "Hello, alok!"},
		{name: "unicode", param: "José", want: "Hello, José!"},
		{name: "trimmed", param: "  alok  ", want: "Hello, alok!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec := echotest.ContextConfig{
				PathValues: echo.PathValues{{Name: "name", Value: tt.param}},
			}.ToContextRecorder(t)

			if err := handlers.GetHello(c); err != nil {
				t.Fatalf("GetHello returned error: %v", err)
			}

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			if got := decodeHello(t, rec.Body.Bytes()); got.Message != tt.want {
				t.Errorf("message = %q, want %q", got.Message, tt.want)
			}
		})
	}
}

func TestGetHelloFromQuery(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/hello?name=alok", nil)
	rec := httptest.NewRecorder()

	if err := handlers.GetHello(e.NewContext(req, rec)); err != nil {
		t.Fatalf("GetHello returned error: %v", err)
	}

	if got := decodeHello(t, rec.Body.Bytes()); got.Message != "Hello, alok!" {
		t.Errorf("message = %q, want %q", got.Message, "Hello, alok!")
	}
}

func TestGetHelloRejectsBadNames(t *testing.T) {
	tests := []struct {
		name  string
		param string
	}{
		{name: "missing", param: ""},
		{name: "blank", param: "   "},
		{name: "too long", param: strings.Repeat("a", 51)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := echotest.ContextConfig{
				PathValues: echo.PathValues{{Name: "name", Value: tt.param}},
			}.ToContextRecorder(t)

			assertBadRequest(t, handlers.GetHello(c))
		})
	}
}

func TestPostHello(t *testing.T) {
	c, rec := echotest.ContextConfig{
		Headers:  map[string][]string{echo.HeaderContentType: {echo.MIMEApplicationJSON}},
		JSONBody: []byte(`{"name":"alok"}`),
	}.ToContextRecorder(t)

	if err := handlers.PostHello(c); err != nil {
		t.Fatalf("PostHello returned error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := decodeHello(t, rec.Body.Bytes()); got.Message != "Hello, alok!" {
		t.Errorf("message = %q, want %q", got.Message, "Hello, alok!")
	}
}

func TestPostHelloRejectsBadBodies(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{not json`},
		{name: "missing name", body: `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := echotest.ContextConfig{
				Headers:  map[string][]string{echo.HeaderContentType: {echo.MIMEApplicationJSON}},
				JSONBody: []byte(tt.body),
			}.ToContextRecorder(t)

			assertBadRequest(t, handlers.PostHello(c))
		})
	}
}

func assertBadRequest(t *testing.T, err error) {
	t.Helper()

	var httpErr *echo.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error = %v, want *echo.HTTPError", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", httpErr.Code, http.StatusBadRequest)
	}
}
