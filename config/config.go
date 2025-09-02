package config

import (
	log "github.com/sirupsen/logrus"

	"github.com/spf13/viper"
)

type Config struct {
	APP_PORT    string
	DB_USER     string
	DB_PORT     string
	DB_HOST     string
	DB_PASSWORD string
	DB_DATABASE string
}

var ENV Config

func LoadConfig() {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err.Error())
	}

	err = viper.Unmarshal(&ENV)
	if err != nil {
		log.Fatal(err.Error())
	}

	log.Println("Server config loaded successfuly!")
}
