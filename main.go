package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ErisSusanto19/workshop-ticket/api"
	"github.com/ErisSusanto19/workshop-ticket/config"
	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB *gorm.DB

func seedInitialData(db *gorm.DB) {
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

	var adminUser model.User
	if err := db.Where("email = ?", "admin@workshop.com").First(&adminUser).Error; err == gorm.ErrRecordNotFound {
		var adminRole model.Role
		if err := db.Where("name = ?", "ADMIN").First(&adminRole).Error; err != nil {
			log.Fatalf("Could not find ADMIN role to seeds admin user: %v", err)
			return
		}

		adminPassword := os.Getenv("ADMIN_DEFAULT_PASSWORD")
		if adminPassword == "" {
			adminPassword = "password123"
		}

		passwordHash, _ := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)

		adminUser := model.User{
			Name:     "Admin User",
			Email:    "admin@workshop.com",
			Password: string(passwordHash),
			RoleID:   adminRole.ID,
		}

		db.Create(&adminUser)
		log.Printf("Seeded admin user: %s", adminUser.Email)
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not load .env file")
	}

	DB = config.ConnectDatabase()

	DB.AutoMigrate(&model.Role{}, &model.User{}, &model.Workshop{}, &model.Order{}, &model.OrderItem{})

	seedInitialData(DB)

	userRepository := repository.NewUserRepository(DB)
	userService := service.NewUserService(userRepository)
	userHandler := api.NewUserHandler(userService)

	workshopRepository := repository.NewWorkshopRepository(DB)
	workshopService := service.NewWorkshopService(workshopRepository)
	workshopHandler := api.NewWorkshopHandler(workshopService)

	orderRepository := repository.NewOrderRepository(DB)
	orderService := service.NewOrderService(orderRepository, workshopRepository, DB)
	orderHandler := api.NewOrderHandler(orderService)

	router := gin.Default()
	apiV1 := router.Group("/api/v1")

	apiV1.POST("/users/register", userHandler.RegisterUser)
	apiV1.POST("/users/login", userHandler.LoginUser)
	apiV1.GET("/profile", api.AuthMiddleware(), userHandler.ProfileUser)

	apiV1.GET("/workshops", api.AuthMiddleware(), workshopHandler.GetAllWorkshops)
	apiV1.GET("/workshops/:id", api.AuthMiddleware(), workshopHandler.GetWorkshopeByID)

	apiV1.POST("workshops", api.AuthMiddleware(), api.RequireRole("ADMIN"), workshopHandler.CreateWorkshop)
	apiV1.PUT("workshops/:id", api.AuthMiddleware(), api.RequireRole("ADMIN"), workshopHandler.UpdateWorkshop)
	apiV1.DELETE("workshops/:id", api.AuthMiddleware(), api.RequireRole("ADMIN"), workshopHandler.DeleteWorkshop)

	apiV1.POST("/orders", api.AuthMiddleware(), api.RequireRole("MEMBER"), orderHandler.CreateOrder)
	apiV1.GET("/orders", api.AuthMiddleware(), orderHandler.GetUserOrders)

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	log.Println("Server is running on port 8080")
	router.Run(":8080")
}
