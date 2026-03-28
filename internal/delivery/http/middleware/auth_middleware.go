package middleware

import (
	"golang-clean/internal/model"
	"golang-clean/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

func NewAuth(userUseCase *usecase.UserUseCase) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		request := &model.VerifyUserRequest{
			Token: ctx.Get("Authorization", "NOT_FOUND"),
		}

		auth, err := userUseCase.Verify(request)
		if err != nil {
			return fiber.ErrUnauthorized
		}

		ctx.Locals("auth", auth)
		return ctx.Next()
	}
}

func GetUser(ctx *fiber.Ctx) *model.Auth {
	auth := ctx.Locals("auth")
	if auth == nil {
		return nil
	}
	return auth.(*model.Auth)
}
