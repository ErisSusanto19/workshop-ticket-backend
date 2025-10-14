package api

import (
	"net/http"
	"strings"

	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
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

	newUser, err := h.userService.RegisterInput(serviceInput)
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
