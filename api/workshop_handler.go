package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ErisSusanto19/workshop-ticket/service"
	"github.com/gin-gonic/gin"
)

type WorkshophHandler struct {
	workshopService service.WorkshopService
}

func NewWorkshopHandler(workshopService service.WorkshopService) *WorkshophHandler {
	return &WorkshophHandler{workshopService: workshopService}
}

type CreateWorkshopInputApi struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Quota       int       `json:"quota" binding:"required,gte=0"`
	Price       float64   `json:"price" binding:"required,gte=0.0"`
	StartTime   time.Time `json:"startTime" binding:"required"`
	EndTime     time.Time `json:"endTime" binding:"required"`
}

type UpdateWorkshopInputApi struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Quota       int       `json:"quota" binding:"required,gte=0"`
	Price       float64   `json:"price" binding:"required,gte=0.0"`
	StartTime   time.Time `json:"startTime" binding:"required"`
	EndTime     time.Time `json:"endTime" binding:"required"`
}

type WorkshopResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Quota       int       `json:"quota"`
	Price       float64   `json:"price"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
}

func (h *WorkshophHandler) CreateWorkshop(c *gin.Context) {
	var input CreateWorkshopInputApi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	serviceInput := service.CreateWorkshopInput{
		Name:        input.Name,
		Description: input.Description,
		Quota:       input.Quota,
		Price:       input.Price,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
	}

	newWorkshop, err := h.workshopService.CreateWorkshop(serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workshop"})
		return
	}

	response := WorkshopResponse{
		ID:          newWorkshop.ID,
		Name:        newWorkshop.Name,
		Description: newWorkshop.Description,
		Quota:       input.Quota,
		Price:       input.Price,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
	}

	c.JSON(http.StatusCreated, response)
}

func (h *WorkshophHandler) GetAllWorkshops(c *gin.Context) {
	workshops, err := h.workshopService.GetAllWorkshops()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch workshops"})
		return
	}

	var response []WorkshopResponse
	for _, workshop := range workshops {
		response = append(response, WorkshopResponse{
			ID:          workshop.ID,
			Name:        workshop.Name,
			Description: workshop.Description,
			Quota:       workshop.Quota,
			Price:       workshop.Price,
			StartTime:   workshop.StartTime,
			EndTime:     workshop.EndTime,
		})
	}

	c.JSON(http.StatusOK, response)
}

func (h *WorkshophHandler) GetWorkshopeByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	workshop, err := h.workshopService.GetWorkshopeByID(uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch workshop"})
	}

	response := WorkshopResponse{
		ID:          workshop.ID,
		Name:        workshop.Name,
		Description: workshop.Description,
		Quota:       workshop.Quota,
		Price:       workshop.Price,
		StartTime:   workshop.StartTime,
		EndTime:     workshop.EndTime,
	}

	c.JSON(http.StatusOK, response)
}

func (h *WorkshophHandler) UpdateWorkshop(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var input UpdateWorkshopInputApi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	serviceInput := service.UpdateWorkshopInput{
		Name:        &input.Name,
		Description: &input.Description,
		Quota:       &input.Quota,
		Price:       &input.Price,
		StartTime:   &input.StartTime,
		EndTime:     &input.EndTime,
	}

	updatedWorkshop, err := h.workshopService.UpdateWorkshop(uint(id), serviceInput)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update workshop"})
		return
	}

	response := WorkshopResponse{
		ID:          updatedWorkshop.ID,
		Name:        updatedWorkshop.Name,
		Description: updatedWorkshop.Description,
		Quota:       updatedWorkshop.Quota,
		Price:       updatedWorkshop.Price,
		StartTime:   updatedWorkshop.StartTime,
		EndTime:     updatedWorkshop.EndTime,
	}

	c.JSON(http.StatusOK, response)
}

func (h *WorkshophHandler) DeleteWorkshop(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.workshopService.DeleteteWorkshop(uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workshop"})
		return
	}

	c.Status(http.StatusNoContent)
}
