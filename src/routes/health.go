package routes

import (
	"github.com/alok-pandit/scratchpad/src/handlers"
	"github.com/labstack/echo/v5"
)

func HealthRouter(g *echo.Group) {
	g.GET("", handlers.GetHealth)
}
