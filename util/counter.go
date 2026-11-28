package util

import (
	"slices"

	"github.com/gofiber/fiber/v3"
)

func CountRequests(skip ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !slices.Contains(skip, c.Path()) {
			IncrementRequest()
		}
		return c.Next()
	}
}