package repositories

import (
	"database/sql"
)

type Transaction struct {
	ID         int64
	MerchantID int
	Amount     int64
	Fee        int64
	Date       string
}

type TransactionRepository struct {
	DB *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

func (r *TransactionRepository) FetchBatch(limit int, lastID int64, from string, to string) ([]Transaction, error) {
	rows, err := r.DB.Query(`
	SELECT id, merchant_id, amount_cents, fee_cents, DATE(paid_at)
	FROM transactions
	WHERE status = 'PAID'
	AND paid_at >= $2
	AND paid_at <= $3
	AND id > $1
	ORDER BY id
	LIMIT $4
`, lastID, from, to, limit)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Transaction

	for rows.Next() {
		var t Transaction
		rows.Scan(&t.ID, &t.MerchantID, &t.Amount, &t.Fee, &t.Date)
		result = append(result, t)
	}

	return result, nil
}

func (r *TransactionRepository) Count(from string, to string) (int, error) {
	var total int

	err := r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM transactions
		WHERE status = 'PAID'
		AND paid_at >= $1
		AND paid_at <= $2
	`, from, to).Scan(&total)

	return total, err
}

func (r *JobRepository) SetTotal(jobID string, total int) {
	r.DB.Exec(`
		UPDATE jobs SET total=$1 WHERE id=$2
	`, total, jobID)
}
