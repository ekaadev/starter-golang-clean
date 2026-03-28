package config

import (
	"strings"

	"github.com/spf13/viper"
)

func NewViper() *viper.Viper {
	config := viper.New()
	config.SetConfigName("config")
	config.SetConfigType("json")
	config.AddConfigPath(".")
	config.AddConfigPath("..")
	err := config.ReadInConfig()
	if err != nil {
		panic(err)
	}

	// Allow environment variables to override config.json values.
	// Mapping: DATABASE_USERNAME → database.username
	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	config.AutomaticEnv()

	return config
}
