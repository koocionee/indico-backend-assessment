package services

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"sync"

	"github.com/ciwanridwan/indico-backend-assessment/internal/repositories"
)

type SettlementService struct {
	Repo    *repositories.SettlementRepository
	JobRepo *repositories.JobRepository
	TxRepo  *repositories.TransactionRepository
}

func NewSettlementService(r *repositories.SettlementRepository, j *repositories.JobRepository, t *repositories.TransactionRepository) *SettlementService {
	return &SettlementService{Repo: r, JobRepo: j, TxRepo: t}
}

func (s *SettlementService) Run(jobID string, from string, to string) {
	os.MkdirAll("/tmp/settlements", os.ModePerm)
	filePath := fmt.Sprintf("/tmp/settlements/%s.csv", jobID)

	file, err := os.Create(filePath)
	if err != nil {
		s.JobRepo.Fail(jobID, err.Error())
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// header
	writer.Write([]string{
		"merchant_id", "date", "gross", "fee", "net", "txn_count",
	})

	ctx, cancel := context.WithCancel(context.Background())
	RegisterJob(jobID, cancel)
	defer cancel() // cleanup

	total, err := s.TxRepo.Count(from, to)
	if err != nil {
		s.JobRepo.Fail(jobID, err.Error())
		return
	}

	s.JobRepo.SetTotal(jobID, total)
	s.JobRepo.UpdateStatus(jobID, "RUNNING")

	workerCount := 4
	batchSize := 5000

	jobQueue := make(chan JobBatch, workerCount)
	resultChan := make(chan []AggregateResult, workerCount)

	// 1. START WORKERS
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go worker(ctx, jobQueue, resultChan, &wg)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 2. FETCH
	go func() {
		var lastID int64 = 0

		processed := 0
		for {
			select {
			case <-ctx.Done():
				close(jobQueue)
				return
			default:
			}

			rows, err := s.TxRepo.FetchBatch(batchSize, lastID, from, to)
			if err != nil || len(rows) == 0 {
				break
			}

			jobQueue <- JobBatch{Rows: rows}
			lastID = rows[len(rows)-1].ID

			processed += len(rows)
			s.JobRepo.UpdateProgress(jobID, processed, total)
		}

		close(jobQueue)
	}()

	done := make(chan struct{})
	// 3. WRITER
	go func() {
		for results := range resultChan {
			for _, r := range results {

				// 1. UPSERT DB
				err := s.Repo.Upsert(repositories.SettlementRow{
					MerchantID: r.MerchantID,
					Date:       r.Date,
					Gross:      r.Gross,
					Fee:        r.Fee,
					Net:        r.Net,
					TxnCount:   r.Count,
				}, jobID)

				if err != nil {
					s.JobRepo.Fail(jobID, err.Error())
					return
				}

				// 2. WRITE CSV
				err = writer.Write([]string{
					fmt.Sprintf("%d", r.MerchantID),
					r.Date,
					fmt.Sprintf("%d", r.Gross),
					fmt.Sprintf("%d", r.Fee),
					fmt.Sprintf("%d", r.Net),
					fmt.Sprintf("%d", r.Count),
				})

				if err != nil {
					s.JobRepo.Fail(jobID, err.Error())
					return
				}
			}
		}

		done <- struct{}{}
	}()

	<-done

	s.JobRepo.Complete(jobID, filePath)
}
