package repositories

import (
	"database/sql"
)

type ProductRepository struct {
	DB *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

// reduce stock safely
func (r *ProductRepository) DecreaseStock(productID int, quantity int) (bool, error) {
	var id int

	err := r.DB.QueryRow(`
		UPDATE products
		SET stock = stock - $2
		WHERE id = $1 AND stock >= $2
		RETURNING id
	`, productID, quantity).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil // OUT OF STOCK
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
