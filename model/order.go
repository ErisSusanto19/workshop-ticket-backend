package model

import "time"

type Order struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	UserID      uint        `json:"userId"`
	User        User        `json:"user" gorm:"foreignKey:UserID"`
	TotalAmount float64     `json:"totalAmount"`
	Status      string      `json:"status" gorm:"size=50"`
	OrderItems  []OrderItem `json:"orderItems"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}
