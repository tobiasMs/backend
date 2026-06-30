package domain

import "time"

type Order struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	OrderNumber    string      `gorm:"type:varchar(100);uniqueIndex;not null" json:"order_number"`
	UserID         *uint       `json:"user_id"` // nullable
	User           *User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	MemberID       *uint       `json:"member_id"` // nullable
	Member         *Member     `gorm:"foreignKey:MemberID" json:"member,omitempty"`
	DiscountID     *uint       `json:"discount_id"` // nullable
	Discount       *Discount   `gorm:"foreignKey:DiscountID" json:"discount,omitempty"`
	TotalAmount    float64     `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	DiscountAmount float64     `gorm:"type:decimal(10,2);default:0" json:"discount_amount"`
	FinalAmount    float64     `gorm:"type:decimal(10,2);not null" json:"final_amount"`
	Status         string      `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, processing, completed, cancelled
	OrderType      string      `gorm:"type:varchar(50);not null" json:"order_type"`      // dine_in, takeaway, delivery
	OrderItems     []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
	Payment        *Payment    `gorm:"foreignKey:OrderID" json:"payment,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID        uint     `gorm:"primaryKey" json:"id"`
	OrderID   uint     `gorm:"not null" json:"order_id"`
	ProductID uint     `gorm:"not null" json:"product_id"`
	Product   *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity  int      `gorm:"type:int;not null" json:"quantity"`
	UnitPrice float64  `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	TotalPrice float64 `gorm:"type:decimal(10,2);not null" json:"total_price"`
}

type CreateOrderItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

type CreateOrderRequest struct {
	MemberID     *uint                    `json:"member_id"`
	DiscountCode string                   `json:"discount_code"`
	OrderType    string                   `json:"order_type" binding:"required,oneof=dine_in takeaway delivery"`
	Items        []CreateOrderItemRequest `json:"items" binding:"required,dive,required"`
}

type OrderRepository interface {
	Create(order *Order) error
	GetByID(id uint) (*Order, error)
	GetByOrderNumber(orderNumber string) (*Order, error)
	GetAll(status string) ([]Order, error)
	GetByUserID(userID uint) ([]Order, error)
	Update(order *Order) error
}

type OrderUsecase interface {
	Create(userID *uint, req *CreateOrderRequest) (*Order, error)
	GetByID(id uint) (*Order, error)
	GetAll(status string) ([]Order, error)
	GetByUserID(userID uint) ([]Order, error)
	UpdateStatus(id uint, status string) (*Order, error)
}
