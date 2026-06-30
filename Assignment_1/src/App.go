package src

import (
	"Assignment_1/src/routes"

	"github.com/gofiber/fiber/v3"
)

func SetupApp() *fiber.App {


	app:=fiber.New()

	routes.ServerRoutes(app)

	return app
}