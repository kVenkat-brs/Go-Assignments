package controllers

import (
	

	"github.com/gofiber/fiber/v3"
)

func About(c fiber.Ctx) error {

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true,"message":"Data Retrived","Data":"Project Details!!"})
}