package repositories

import "database/sql"

type SettlementRepository struct {
	DB *sql.DB
}

func NewSettlementRepository(db *sql.DB) *SettlementRepository {
	return &SettlementRepository{DB: db}
}

type SettlementRow struct {
	MerchantID int
	Date       string
	Gross      int64
	Fee        int64
	Net        int64
	TxnCount   int
}

func (r *SettlementRepository) Aggregate() ([]SettlementRow, error) {
	rows, err := r.DB.Query(`
		SELECT 
			merchant_id,
			DATE(paid_at) as date,
			SUM(amount_cents) as gross,
			SUM(fee_cents) as fee,
			SUM(amount_cents - fee_cents) as net,
			COUNT(*) as txn_count
		FROM transactions
		WHERE status = 'PAID'
		GROUP BY merchant_id, DATE(paid_at)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SettlementRow

	for rows.Next() {
		var r SettlementRow
		err := rows.Scan(
			&r.MerchantID,
			&r.Date,
			&r.Gross,
			&r.Fee,
			&r.Net,
			&r.TxnCount,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

func (r *SettlementRepository) Upsert(s SettlementRow, runID string) error {
	_, err := r.DB.Exec(`
		INSERT INTO settlements 
		(merchant_id, date, gross_cents, fee_cents, net_cents, txn_count, generated_at, unique_run_id)
		VALUES ($1,$2,$3,$4,$5,$6,NOW(),$7)
		ON CONFLICT (merchant_id, date)
		DO UPDATE SET
			gross_cents = EXCLUDED.gross_cents,
			fee_cents = EXCLUDED.fee_cents,
			net_cents = EXCLUDED.net_cents,
			txn_count = EXCLUDED.txn_count,
			generated_at = NOW(),
			unique_run_id = EXCLUDED.unique_run_id
	`,
		s.MerchantID,
		s.Date,
		s.Gross,
		s.Fee,
		s.Net,
		s.TxnCount,
		runID,
	)

	return err
}
