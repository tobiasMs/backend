package usecase

import (
	"backend/internal/domain"
)

type productUsecase struct {
	productRepo domain.ProductRepository
}

func NewProductUsecase(productRepo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{productRepo: productRepo}
}

// Category
func (u *productUsecase) CreateCategory(category *domain.Category) error {
	return u.productRepo.CreateCategory(category)
}

func (u *productUsecase) GetCategoryByID(id uint) (*domain.Category, error) {
	return u.productRepo.GetCategoryByID(id)
}

func (u *productUsecase) GetAllCategories() ([]domain.Category, error) {
	return u.productRepo.GetAllCategories()
}

func (u *productUsecase) UpdateCategory(category *domain.Category) error {
	return u.productRepo.UpdateCategory(category)
}

func (u *productUsecase) DeleteCategory(id uint) error {
	return u.productRepo.DeleteCategory(id)
}

// Product
func (u *productUsecase) CreateProduct(product *domain.Product) error {
	return u.productRepo.CreateProduct(product)
}

func (u *productUsecase) GetProductByID(id uint) (*domain.Product, error) {
	return u.productRepo.GetProductByID(id)
}

func (u *productUsecase) GetAllProducts() ([]domain.Product, error) {
	return u.productRepo.GetAllProducts()
}

func (u *productUsecase) UpdateProduct(product *domain.Product) error {
	return u.productRepo.UpdateProduct(product)
}

func (u *productUsecase) DeleteProduct(id uint) error {
	return u.productRepo.DeleteProduct(id)
}
