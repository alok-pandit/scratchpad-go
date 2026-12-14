package routes

import (
	"github.com/alok-pandit/scratchpad/src/handlers"
	"github.com/labstack/echo/v5"
)

func HelloRouter(g *echo.Group) {
	g.GET("", handlers.GetHello)
	g.GET("/:name", handlers.GetHello)
	g.POST("", handlers.PostHello)
}
