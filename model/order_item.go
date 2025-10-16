package model

type OrderItem struct {
	ID         uint     `json:"id" gorm:"primaryKey"`
	OrderID    uint     `json:"orderId"`
	WorkshopID uint     `json:"workshopId"`
	Workshop   Workshop `json:"workshop" gorm:"foreignKey:WorkshopID"`
	Quantity   int      `json:"quantity"`
	Price      int      `json:"price"`
}
