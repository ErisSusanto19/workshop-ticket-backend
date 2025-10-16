package repository

import (
	"github.com/ErisSusanto19/workshop-ticket/model"
	"gorm.io/gorm"
)

// Interface
type OrderRepository interface {
	CreateOrder(tx *gorm.DB, order model.Order) (model.Order, error)
	CreateOrderItem(tx *gorm.DB, item model.OrderItem) (model.OrderItem, error)
	FindOrdersByUserID(userID uint) ([]model.Order, error)
}

// Implementation
type orderRepositoryImpl struct {
	db *gorm.DB
}

// Constructor of implementation
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepositoryImpl{db: db}
}

// Methods of implementation
func (r *orderRepositoryImpl) CreateOrder(tx *gorm.DB, order model.Order) (model.Order, error) {
	err := r.db.Create(&order).Error
	if err != nil {
		return model.Order{}, err
	}

	return order, nil
}

func (r *orderRepositoryImpl) CreateOrderItem(tx *gorm.DB, item model.OrderItem) (model.OrderItem, error) {
	err := r.db.Create(&item).Error
	if err != nil {
		return model.OrderItem{}, err
	}

	return item, nil
}

func (r *orderRepositoryImpl) FindOrdersByUserID(userID uint) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.Where("user_id = ?", userID).Preload("OrderItems.Workshop").Find(&orders).Error
	if err != nil {
		return orders, err
	}

	return orders, nil
}
