package main

import (
	"log"
	"net/http"

	"github.com/ErisSusanto19/workshop-ticket/config"
	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var DB *gorm.DB

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not load .env file")
	}

	DB = config.ConnectDatabase()

	DB.AutoMigrate(&model.Role{}, &model.User{})

	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.Run(":8080")
}
