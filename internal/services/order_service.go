package services

import (
	"errors"

	"github.com/ciwanridwan/indico-backend-assessment/internal/repositories"
)

var ErrOutOfStock = errors.New("OUT_OF_STOCK")

type OrderService struct {
	OrderRepo   *repositories.OrderRepository
	ProductRepo *repositories.ProductRepository
}

func NewOrderService(orderRepo *repositories.OrderRepository, productRepo *repositories.ProductRepository) *OrderService {
	return &OrderService{
		OrderRepo:   orderRepo,
		ProductRepo: productRepo,
	}
}

func (s *OrderService) CreateOrder(productID int, quantity int, buyerID string) (int, error) {
	tx, _ := s.OrderRepo.DB.Begin()
	ok, err := s.ProductRepo.DecreaseStock(productID, quantity)
	if err != nil {
		return 0, err
	}

	if !ok {
		return 0, ErrOutOfStock

	}

	output, err := s.OrderRepo.CreateOrder(productID, quantity, buyerID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	tx.Commit()
	return output, nil
}

func (s *OrderService) GetOrderById(id int) (int, int, string, error) {
	return s.OrderRepo.GetOrderById(id)
}
