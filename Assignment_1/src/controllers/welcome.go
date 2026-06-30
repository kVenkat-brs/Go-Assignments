package controllers

import "github.com/gofiber/fiber/v3"

func WelcomeMessage(c fiber.Ctx) error {

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success":true,"message":"Hello Welcome to the project!!"})

}