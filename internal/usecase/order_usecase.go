package usecase

import (
	"backend/internal/domain"
	"fmt"
	"math/rand"
	"time"
)

type orderUsecase struct {
	orderRepo    domain.OrderRepository
	productRepo  domain.ProductRepository
	memberRepo   domain.MemberRepository
	discountRepo domain.DiscountRepository
}

func NewOrderUsecase(
	orderRepo domain.OrderRepository,
	productRepo domain.ProductRepository,
	memberRepo domain.MemberRepository,
	discountRepo domain.DiscountRepository,
) domain.OrderUsecase {
	return &orderUsecase{
		orderRepo:    orderRepo,
		productRepo:  productRepo,
		memberRepo:   memberRepo,
		discountRepo: discountRepo,
	}
}

func (u *orderUsecase) Create(userID *uint, req *domain.CreateOrderRequest) (*domain.Order, error) {
	// Generate order number: ORD-YYYYMMDDHHMMSS-RAND
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	orderNumber := fmt.Sprintf("ORD-%s-%04d", time.Now().Format("20060102150405"), r.Intn(10000))

	var totalAmount float64
	var orderItems []domain.OrderItem

	// Validate items and calculate total amount
	for _, itemReq := range req.Items {
		product, err := u.productRepo.GetProductByID(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("produk ID %d tidak ditemukan", itemReq.ProductID)
		}

		if !product.IsAvailable || product.Stock < itemReq.Quantity {
			return nil, fmt.Errorf("stok produk %s tidak mencukupi atau tidak tersedia", product.Name)
		}

		itemTotalPrice := product.Price * float64(itemReq.Quantity)
		totalAmount += itemTotalPrice

		orderItems = append(orderItems, domain.OrderItem{
			ProductID:  itemReq.ProductID,
			Quantity:   itemReq.Quantity,
			UnitPrice:  product.Price,
			TotalPrice: itemTotalPrice,
		})
	}

	var discountID *uint
	var discountAmount float64

	// Apply discount code if present
	if req.DiscountCode != "" {
		discount, err := u.discountRepo.GetByCode(req.DiscountCode)
		if err == nil {
			now := time.Now()
			// Check validity
			if now.After(discount.ActiveFrom) && now.Before(discount.ActiveTo) {
				if totalAmount >= discount.MinOrderAmount {
					discountID = &discount.ID
					if discount.Type == "percentage" {
						discountAmount = totalAmount * (discount.Value / 100.0)
					} else if discount.Type == "fixed_amount" {
						discountAmount = discount.Value
					}

					if discountAmount > totalAmount {
						discountAmount = totalAmount
					}
				}
			}
		}
	}

	finalAmount := totalAmount - discountAmount

	order := &domain.Order{
		OrderNumber:    orderNumber,
		UserID:         userID,
		MemberID:       req.MemberID,
		DiscountID:     discountID,
		TotalAmount:    totalAmount,
		DiscountAmount: discountAmount,
		FinalAmount:    finalAmount,
		Status:         "pending",
		OrderType:      req.OrderType,
		OrderItems:     orderItems,
	}

	// Save Order & update stocks/points
	err := u.orderRepo.Create(order)
	if err != nil {
		return nil, err
	}

	// Update stock for each product
	for _, item := range order.OrderItems {
		product, err := u.productRepo.GetProductByID(item.ProductID)
		if err == nil {
			product.Stock -= item.Quantity
			if product.Stock <= 0 {
				product.Stock = 0
				product.IsAvailable = false
			}
			_ = u.productRepo.UpdateProduct(product)
		}
	}

	// If member exists, add points: 1 point for each Rp 10.000 spent
	if req.MemberID != nil {
		member, err := u.memberRepo.GetByID(*req.MemberID)
		if err == nil {
			earnedPoints := int(finalAmount / 10000.0)
			member.Points += earnedPoints
			_ = u.memberRepo.Update(member)
		}
	}

	// Fetch full created order details
	return u.orderRepo.GetByID(order.ID)
}

func (u *orderUsecase) GetByID(id uint) (*domain.Order, error) {
	return u.orderRepo.GetByID(id)
}

func (u *orderUsecase) GetAll(status string) ([]domain.Order, error) {
	return u.orderRepo.GetAll(status)
}

func (u *orderUsecase) GetByUserID(userID uint) ([]domain.Order, error) {
	return u.orderRepo.GetByUserID(userID)
}

func (u *orderUsecase) UpdateStatus(id uint, status string) (*domain.Order, error) {
	order, err := u.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	order.Status = status
	err = u.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	return order, nil
}
