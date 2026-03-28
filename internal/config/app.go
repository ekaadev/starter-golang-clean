package config

import (
	delivery "golang-clean/internal/delivery/http"
	"golang-clean/internal/delivery/http/middleware"
	"golang-clean/internal/delivery/http/route"
	gateway "golang-clean/internal/gateway/messaging"
	"golang-clean/internal/repository"
	"golang-clean/internal/usecase"

	"github.com/IBM/sarama"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	Log      *logrus.Logger
	Validate *validator.Validate
	App      *fiber.App
	Producer sarama.SyncProducer
}

func Bootstrap(config *BootstrapConfig) {
	// Repository
	userRepository := repository.NewUserRepository(config.Log)

	// Gateway
	userProducer := gateway.NewUserProducer(config.Producer, config.Log)

	// Use Case
	userUseCase := usecase.NewUserUseCase(config.DB, config.Log, config.Validate, userRepository, userProducer)

	// Controller
	userController := delivery.NewUserController(userUseCase, config.Log)

	// Middleware
	authMiddleware := middleware.NewAuth(userUseCase)

	// Route
	routeConfig := route.RouteConfig{
		App:            config.App,
		UserController: userController,
		AuthMiddleware: authMiddleware,
	}
	routeConfig.Setup()
}
