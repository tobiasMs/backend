package domain

import "time"

type Discount struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"type:varchar(255);not null" json:"name"`
	Code           string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"code"`
	Type           string    `gorm:"type:varchar(50);not null" json:"type"` // percentage, fixed_amount
	Value          float64   `gorm:"type:decimal(10,2);not null" json:"value"`
	MinOrderAmount float64   `gorm:"type:decimal(10,2);default:0" json:"min_order_amount"`
	ActiveFrom     time.Time `json:"active_from"`
	ActiveTo       time.Time `json:"active_to"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DiscountRepository interface {
	Create(discount *Discount) error
	GetByID(id uint) (*Discount, error)
	GetByCode(code string) (*Discount, error)
	GetAll() ([]Discount, error)
	Update(discount *Discount) error
	Delete(id uint) error
}

type DiscountUsecase interface {
	Create(discount *Discount) error
	GetByID(id uint) (*Discount, error)
	GetByCode(code string) (*Discount, error)
	GetAll() ([]Discount, error)
	Update(discount *Discount) error
	Delete(id uint) error
}
