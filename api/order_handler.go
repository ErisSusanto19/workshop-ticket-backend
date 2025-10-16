package api

import (
	"net/http"

	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

type CreateOrderItemInputApi struct {
	WorkshopID uint `json:"workshopId" binding:"required"`
	Quantity   int  `json:"quantity" binding:"required,gt=0"`
}

type CreateOrderInputApi struct {
	Items []CreateOrderItemInputApi `json:"items" binding:"required,min=1"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var input CreateOrderInputApi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("currentUser")
	userID := uint(claims.(jwt.MapClaims)["user_id"].(float64))

	var serviceItems []service.CreateOrderItemInput
	for _, item := range input.Items {
		serviceItems = append(serviceItems, service.CreateOrderItemInput{
			WorkshopID: item.WorkshopID,
			Quantity:   item.Quantity,
		})
	}

	serviceInput := service.CreateOrderInput{
		UserID: userID,
		Items:  serviceItems,
	}

	_, err := h.orderService.CreateOrder(serviceInput)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order created successfully"})
}

func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	claims, _ := c.Get("currentUser")
	userID := uint(claims.(jwt.MapClaims)["user_id"].(float64))

	orders, err := h.orderService.GetUserOrders(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch user orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}
