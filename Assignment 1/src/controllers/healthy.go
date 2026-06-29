package controllers

import "github.com/gofiber/fiber/v3"

func ServerHealth(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success":true,"message":"server is healthy and running!!"})
}