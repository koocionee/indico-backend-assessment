package main

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	_ "github.com/lib/pq"

	"github.com/ciwanridwan/indico-backend-assessment/internal/handlers"
	"github.com/ciwanridwan/indico-backend-assessment/internal/repositories"
	"github.com/ciwanridwan/indico-backend-assessment/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := sql.Open("postgres", "host=localhost port=5433 user=indico_user password=password123 dbname=indico_db sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	productRepo := repositories.NewProductRepository(db)
	orderRepo := repositories.NewOrderRepository(db)
	orderService := services.NewOrderService(orderRepo, productRepo)
	orderHandler := handlers.NewOrderHandler(orderService)

	jobRepo := repositories.NewJobRepository(db)
	jobService := services.NewJobService(jobRepo)

	transcationRepo := repositories.NewTransactionRepository(db)

	settlementRepo := repositories.NewSettlementRepository(db)
	settlementService := services.NewSettlementService(settlementRepo, jobRepo, transcationRepo)

	workerStr := os.Getenv("WORKERS")
	workerCount, err := strconv.Atoi(workerStr)
	log.Printf("Starting with %d worker(s)", workerCount)
	if err != nil || workerCount <= 0 {
		workerCount = 4 // default fallback
	}

	services.StartJobWorkers(workerCount, settlementService)

	jobHandler := handlers.NewJobHandler(jobService, settlementService)

	r := gin.Default()
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/:orderId", orderHandler.GetOrder)
	r.POST("/jobs/settlement", jobHandler.CreateSettlementJob)
	r.POST("/jobs/:id/cancel", jobHandler.CancelJob)
	r.GET("/jobs/:id", jobHandler.GetJob)
	r.Static("/downloads", "/tmp/settlements")

	r.Run(":8080")

}
