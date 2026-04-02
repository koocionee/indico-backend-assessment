package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"

	_ "github.com/lib/pq"
)

const (
	totalRows = 1000000
	batchSize = 5000
	merchants = 50
)

func main() {
	connStr := "host=localhost port=5433 user=indico_user password=password123 dbname=indico_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}
	defer db.Close()

	start := time.Now()

	seedProducts(db)
	seedTransactions(db)

	fmt.Printf("Seeding completed in %s\n", time.Since(start))
}

func seedTransactions(db *sql.DB) {
	for i := 0; i < totalRows; i += batchSize {
		tx, err := db.Begin()
		if err != nil {
			log.Fatal("Error starting transaction: ", err)
		}

		stmt, err := tx.Prepare(`
		INSERT INTO transactions (
		merchant_id, amount_cents, fee_cents, status, paid_at)
		VALUES ($1, $2, $3, $4, $5)`)

		if err != nil {
			log.Fatal("Error preparing statement: ", err)
		}

		for j := 0; j < batchSize && i+j < totalRows; j++ {
			merchantID := rand.Intn(merchants) + 1
			amountCents := rand.Intn(10000) + 1000 // $10.00 to $1000.00
			feeCents := amountCents / 20           // ~5% fee
			status := "PAID"

			if rand.Float32() < 0.1 {
				status = "FAILED"
			}

			paidAt := time.Now().AddDate(0, 0, -rand.Intn(30))

			_, err := stmt.Exec(merchantID, amountCents, feeCents, status, paidAt)
			if err != nil {
				log.Fatal("Error executing statement: ", err)
			}
		}

		stmt.Close()
		tx.Commit()

		fmt.Printf("Inserted %d/%d transactions...\n", i+batchSize, totalRows)
	}
}

func seedProducts(db *sql.DB) {
	_, err := db.Exec(`
	INSERT INTO 
		products (id, name, stock) 
	VALUES
		(1, 'Limited Product', 100) 
	ON CONFLICT (id) DO NOTHING
	`)
	if err != nil {
		log.Println(err)
	}
}
