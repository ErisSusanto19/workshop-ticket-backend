package api

import (
	"net/http"
	"strings"

	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService}
}

// DTO API layer
type RegisterUserInputAPI struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginUserInputAPI struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"Password" binding:"required"`
}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type LogineResponse struct {
	Token string `json:"token"`
}

// Handler methods
func (h *UserHandler) RegisterUser(c *gin.Context) {
	var input RegisterUserInputAPI

	err := c.ShouldBindJSON(&input)
	if err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			errorMessages := make([]string, len(validationErrs))
			for i, e := range validationErrs {
				errorMessages[i] = "Error on field '" + e.Field() + "', condition: " + e.ActualTag()
			}

			c.JSON(http.StatusBadRequest, gin.H{"errors: ": errorMessages})
			return
		}
	}

	// Mapping DTO API layer to DTO service layer
	serviceInput := service.RegisterUserInput{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}

	newUser, err := h.userService.RegisterUser(serviceInput)
	if err != nil {
		if strings.Contains(err.Error(), "Email already registered") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occured"})
		return
	}

	response := UserResponse{
		ID:    newUser.ID,
		Name:  newUser.Name,
		Email: newUser.Email,
		Role:  newUser.Role.Name,
	}

	c.JSON(http.StatusCreated, response)
}

func (h *UserHandler) LoginUser(c *gin.Context) {
	var input LoginUserInputAPI

	err := c.ShouldBindJSON(&input)
	if err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			errMessages := make([]string, len(validationErrs))
			for i, e := range validationErrs {
				errMessages[i] = "Error on field '" + e.Field() + "', condition: " + e.ActualTag()
			}
			c.JSON(http.StatusBadRequest, gin.H{"errors": errMessages})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid json format"})
		return
	}

	serviceInput := service.LoginUserInput{
		Email:    input.Email,
		Password: input.Password,
	}

	token, err := h.userService.LoginUser(serviceInput)
	if err != nil {
		if strings.Contains(err.Error(), "Invalid email or password") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occured"})
		return
	}

	response := LogineResponse{
		Token: token,
	}

	c.JSON(http.StatusOK, response)
}

func (h *UserHandler) ProfileUser(c *gin.Context) {
	currentUser, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
		return
	}

	claims, ok := currentUser.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user claims"})
		return
	}

	userID := uint(claims["user_id"].(float64))

	user, err := h.userService.GetUserProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	}

	response := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role.Name,
	}

	c.JSON(http.StatusOK, response)
}
