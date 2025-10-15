package model

type OrderItem struct {
	ID         uint     `json:"id" gorm:"primaryKey"`
	OrderID    uint     `json:"orderId"`
	WorkshopId uint     `json:"workshopId"`
	Workshop   Workshop `json:"workshop" gorm:"foreignKey:WorkshopID"`
	Quantity   uint     `json:"quantity"`
	Price      float64  `json:"price"`
	Subtotal   float64  `json:"subtotal"`
}
