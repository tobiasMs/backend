package domain

import "time"

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CategoryID  uint      `gorm:"not null" json:"category_id"`
	Category    Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	SKU         string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"sku"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock       int       `gorm:"type:int;not null" json:"stock"`
	IsAvailable bool      `gorm:"type:boolean;default:true" json:"is_available"`
	ImageURL    string    `gorm:"type:varchar(255)" json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductRepository interface {
	CreateCategory(category *Category) error
	GetCategoryByID(id uint) (*Category, error)
	GetAllCategories() ([]Category, error)
	UpdateCategory(category *Category) error
	DeleteCategory(id uint) error

	CreateProduct(product *Product) error
	GetProductByID(id uint) (*Product, error)
	GetProductBySKU(sku string) (*Product, error)
	GetAllProducts() ([]Product, error)
	UpdateProduct(product *Product) error
	DeleteProduct(id uint) error
}

type ProductUsecase interface {
	CreateCategory(category *Category) error
	GetCategoryByID(id uint) (*Category, error)
	GetAllCategories() ([]Category, error)
	UpdateCategory(category *Category) error
	DeleteCategory(id uint) error

	CreateProduct(product *Product) error
	GetProductByID(id uint) (*Product, error)
	GetAllProducts() ([]Product, error)
	UpdateProduct(product *Product) error
	DeleteProduct(id uint) error
}
