package handlers

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/alok-pandit/scratchpad/src/models"
	"github.com/labstack/echo/v5"
)

const maxNameLength = 50

// GetHello greets the name from the path (/hello/:name) or, when the path
// value is absent, from the query string (/hello?name=...).
func GetHello(c *echo.Context) error {
	name := c.Param("name")
	if name == "" {
		name = c.QueryParam("name")
	}

	return greet(c, name)
}

// PostHello greets the name from a JSON body: {"name": "..."}.
func PostHello(c *echo.Context) error {
	var req models.HelloRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	return greet(c, req.Name)
}

func greet(c *echo.Context, raw string) error {
	name := strings.TrimSpace(raw)
	if name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return echo.NewHTTPError(http.StatusBadRequest, "name must be at most 50 characters")
	}

	return c.JSON(http.StatusOK, models.HelloResponse{
		Message: "Hello, " + name + "!",
	})
}
