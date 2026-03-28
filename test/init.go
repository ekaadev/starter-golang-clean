package test

import (
	"golang-clean/internal/config"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var viperConfig *viper.Viper
var log *logrus.Logger
var db *gorm.DB
var validate *validator.Validate
var app *fiber.App

func init() {
	viperConfig = config.NewViper()
	log = config.NewLogger(viperConfig)
	db = config.NewDatabase(viperConfig, log)
	validate = config.NewValidator(viperConfig)
	app = config.NewFiber(viperConfig)
	producer := config.NewKafkaProducer(viperConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		Log:      log,
		Validate: validate,
		App:      app,
		Producer: producer,
	})
}
