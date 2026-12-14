package initiator

import (
	"log"
	"os"

	"github.com/alok-pandit/scratchpad/src/app"
	"github.com/alok-pandit/scratchpad/src/routes"
)

func Initialize() {

	e := app.GetApp()

	api := e.Group("/api")

	routes.HelloRouter(api.Group("/hello"))
	routes.HealthRouter(api.Group("/health"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(e.Start(":" + port))

}
