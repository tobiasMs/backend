package usecase

import (
	"backend/internal/domain"
)

type discountUsecase struct {
	discountRepo domain.DiscountRepository
}

func NewDiscountUsecase(discountRepo domain.DiscountRepository) domain.DiscountUsecase {
	return &discountUsecase{discountRepo: discountRepo}
}

func (u *discountUsecase) Create(discount *domain.Discount) error {
	return u.discountRepo.Create(discount)
}

func (u *discountUsecase) GetByID(id uint) (*domain.Discount, error) {
	return u.discountRepo.GetByID(id)
}

func (u *discountUsecase) GetByCode(code string) (*domain.Discount, error) {
	return u.discountRepo.GetByCode(code)
}

func (u *discountUsecase) GetAll() ([]domain.Discount, error) {
	return u.discountRepo.GetAll()
}

func (u *discountUsecase) Update(discount *domain.Discount) error {
	return u.discountRepo.Update(discount)
}

func (u *discountUsecase) Delete(id uint) error {
	return u.discountRepo.Delete(id)
}
