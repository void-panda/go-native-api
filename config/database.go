package config

import (
	"fmt"
	"go-native-api/src/models"

	log "github.com/sirupsen/logrus"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	connection := fmt.Sprintf(
		"%v:%v@tcp(%v:%v)/%v?parseTime=true&loc=Asia%vMakassar",
		ENV.DB_USER, ENV.DB_PASSWORD, ENV.DB_HOST, ENV.DB_PORT, ENV.DB_DATABASE, "%2F",
	)

	db, err := gorm.Open(mysql.Open(connection), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&models.Author{}, &models.Book{})

	DB = db

	log.Println("Database connected!")
}
