package service

import (
	// "encoding/json"
	"errors"
	// "fmt"
	"log"

	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DTO service layer
type CreateOrderItemInput struct {
	WorkshopID uint
	Quantity   int
}

type CreateOrderInput struct {
	UserID uint
	Items  []CreateOrderItemInput
}

// Interface
type OrderService interface {
	CreateOrder(input CreateOrderInput) (model.Order, error)
	GetUserOrders(userID uint) ([]model.Order, error)
}

// Implementation
type orderServiceImpl struct {
	orderRepository    repository.OrderRepository
	workshopRepository repository.WorkshopRepository
	db                 *gorm.DB
}

// Constructor of implementation
func NewOrderService(orderRepo repository.OrderRepository, workshopRepo repository.WorkshopRepository, db *gorm.DB) OrderService {
	return &orderServiceImpl{orderRepository: orderRepo, workshopRepository: workshopRepo, db: db}
}

// Methods of implementation
func (s *orderServiceImpl) GetUserOrders(userID uint) ([]model.Order, error) {
	return s.orderRepository.FindOrdersByUserID(userID)
}

func (s *orderServiceImpl) CreateOrder(input CreateOrderInput) (model.Order, error) {
	var newOrder model.Order
	var totalAmount int = 0

	// b, _ := json.MarshalIndent(input, "", "  ")
	// fmt.Println("===> CreateOrder input:", string(b))

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var orderItems []model.OrderItem
		var workshopsToUpdate []model.Workshop

		for _, item := range input.Items {
			var workshop model.Workshop

			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&workshop, item.WorkshopID).Error
			if err != nil {
				return errors.New("Workshop not found")
			}

			if workshop.Quota < item.Quantity {
				return errors.New("Insufficient quota for workshop: " + workshop.Name)
			}

			workshop.Quota -= item.Quantity
			workshopsToUpdate = append(workshopsToUpdate, workshop)
			totalAmount += int(workshop.Price) * item.Quantity

			orderItems = append(orderItems, model.OrderItem{
				WorkshopID: workshop.ID,
				Quantity:   item.Quantity,
				Price:      int(workshop.Price),
			})
		}

		order := model.Order{
			UserID:      input.UserID,
			TotalAmount: totalAmount,
			Status:      "PENDING",
		}

		createdOrder, err := s.orderRepository.CreateOrder(tx, order)
		if err != nil {
			return err
		}

		for i := range orderItems {
			orderItems[i].OrderID = createdOrder.ID
			_, err := s.orderRepository.CreateOrderItem(tx, orderItems[i])
			if err != nil {
				return err
			}
		}

		for _, ws := range workshopsToUpdate {
			err := tx.Save(&ws).Error
			if err != nil {
				return err
			}
		}

		newOrder = createdOrder
		newOrder.OrderItems = orderItems

		return nil
	})

	if err != nil {
		log.Printf("Transaction failed: %v", err)
		return model.Order{}, err
	}

	return newOrder, nil
}
