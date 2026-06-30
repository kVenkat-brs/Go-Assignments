package src

import (
	"github.com/kVenkat-brs/Go-Assignments/tree/master/Assignment_1/src/routes"

	"github.com/gofiber/fiber/v3"
)

func SetupApp() *fiber.App {


	app:=fiber.New()

	routes.ServerRoutes(app)

	return app
}