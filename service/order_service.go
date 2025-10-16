package service

import (
	"errors"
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
	var totalAmount float64 = 0

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var orderItems []model.OrderItem
		var workshopsToUpdate []model.Workshop

		for _, item := range input.Items {
			var workshop model.Workshop
			var subtotal float64 = 0

			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&workshop, item.WorkshopID).Error
			if err != nil {
				return errors.New("Workshop not found")
			}

			if workshop.Quota < item.Quantity {
				return errors.New("Insufficient quota for workshop: " + workshop.Name)
			}

			workshop.Quota -= item.Quantity
			workshopsToUpdate = append(workshopsToUpdate, workshop)
			subtotal = workshop.Price * float64(item.Quantity)
			totalAmount += subtotal

			orderItems = append(orderItems, model.OrderItem{
				WorkshopId: workshop.ID,
				Quantity:   uint(item.Quantity),
				Price:      workshop.Price,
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
			orderItems[i].OrderID = order.ID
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
