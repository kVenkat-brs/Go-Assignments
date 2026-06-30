package routes

import (
	"Assignment_1/src/controllers"

	"github.com/gofiber/fiber/v3"
)

func ServerRoutes(app *fiber.App) {

	auth := app.Group("/")

	auth.Get("healthy", controllers.ServerHealth)
	auth.Get("welcome",controllers.WelcomeMessage)
	auth.Get("about",controllers.About)

}