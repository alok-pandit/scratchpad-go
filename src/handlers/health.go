package handlers

import (
	"net/http"

	"github.com/alok-pandit/scratchpad/src/models"
	"github.com/labstack/echo/v5"
)

// GetHealth reports that the service is up.
func GetHealth(c *echo.Context) error {
	return c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
}
