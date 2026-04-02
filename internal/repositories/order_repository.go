package repositories

import (
	"database/sql"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) CreateOrder(productID int, quantity int, buyerID string) (int, error) {
	var orderId int

	err := r.DB.QueryRow(`
		INSERT INTO orders (product_id, quantity, buyer_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, productID, quantity, buyerID).Scan(&orderId)

	return orderId, err
}

func (r *OrderRepository) GetOrderById(id int) (int, int, string, error) {
	var productId, quantity int
	var buyerId string

	err := r.DB.QueryRow(`
		SELECT product_id, quantity, buyer_id
		FROM orders
		WHERE id = $1
	`, id).Scan(&productId, &quantity, &buyerId)

	return productId, quantity, buyerId, err
}
