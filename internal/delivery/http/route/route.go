package route

import (
	delivery "golang-clean/internal/delivery/http"

	"github.com/gofiber/fiber/v2"
)

type RouteConfig struct {
	App            *fiber.App
	UserController *delivery.UserController
	AuthMiddleware fiber.Handler
}

func (c *RouteConfig) Setup() {
	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("/api/users", c.UserController.Register)
	c.App.Post("/api/users/_login", c.UserController.Login)
}

func (c *RouteConfig) SetupAuthRoute() {
	auth := c.App.Group("/api", c.AuthMiddleware)
	auth.Delete("/users", c.UserController.Logout)
	auth.Get("/users/_current", c.UserController.GetCurrent)
	auth.Patch("/users/_current", c.UserController.Update)
}
