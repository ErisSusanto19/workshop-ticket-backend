package main

import (
	"log"
	"net/http"

	"github.com/ErisSusanto19/workshop-ticket/api"
	"github.com/ErisSusanto19/workshop-ticket/config"
	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var DB *gorm.DB

func seedRoles(db *gorm.DB) {
	roles := []model.Role{
		{Name: "ADMIN"},
		{Name: "MEMBER"},
	}

	for _, role := range roles {
		var existingRole model.Role

		result := db.Where("name = ?", role.Name).First(&existingRole)

		if result.Error == gorm.ErrRecordNotFound {
			db.Create(&role)

			log.Printf("Seeded role: %s", role.Name)
		}
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not load .env file")
	}

	DB = config.ConnectDatabase()

	DB.AutoMigrate(&model.Role{}, &model.User{})

	seedRoles(DB)

	userRepository := repository.NewUserRepository(DB)

	userService := service.NewUserService(userRepository)

	userHandler := api.NewUserHandler(userService)

	router := gin.Default()

	apiV1 := router.Group("/api/v1")

	apiV1.POST("/users/register", userHandler.RegisterUser)
	apiV1.POST("/users/login", userHandler.LoginUser)
	apiV1.GET("/profile", api.AuthMiddleware(), userHandler.ProfileUser)

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	log.Println("Server is running on port 8080")
	router.Run(":8080")
}
