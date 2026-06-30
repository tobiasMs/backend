package repository

import (
	"backend/internal/domain"
	"gorm.io/gorm"
)

type discountRepository struct {
	db *gorm.DB
}

func NewDiscountRepository(db *gorm.DB) domain.DiscountRepository {
	return &discountRepository{db: db}
}

func (r *discountRepository) Create(discount *domain.Discount) error {
	return r.db.Create(discount).Error
}

func (r *discountRepository) GetByID(id uint) (*domain.Discount, error) {
	var discount domain.Discount
	err := r.db.First(&discount, id).Error
	if err != nil {
		return nil, err
	}
	return &discount, nil
}

func (r *discountRepository) GetByCode(code string) (*domain.Discount, error) {
	var discount domain.Discount
	err := r.db.Where("code = ?", code).First(&discount).Error
	if err != nil {
		return nil, err
	}
	return &discount, nil
}

func (r *discountRepository) GetAll() ([]domain.Discount, error) {
	var discounts []domain.Discount
	err := r.db.Find(&discounts).Error
	return discounts, err
}

func (r *discountRepository) Update(discount *domain.Discount) error {
	return r.db.Save(discount).Error
}

func (r *discountRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Discount{}, id).Error
}
