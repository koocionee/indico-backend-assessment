package services

import (
	"context"
	"fmt"
	"sync"

	"github.com/ciwanridwan/indico-backend-assessment/internal/repositories"
)

type JobBatch struct {
	Rows []repositories.Transaction
}

type Transaction struct {
	MerchantID int
	Amount     int
	Fee        int
	Date       string
}

func worker(ctx context.Context, jobQueue <-chan JobBatch, resultChan chan<- []AggregateResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			// job cancelled
			return

		case batch, ok := <-jobQueue:
			if !ok {
				return
			}

			result := make(map[string]AggregateResult)

			for _, t := range batch.Rows {
				key := fmt.Sprintf("%d_%s", t.MerchantID, t.Date)

				r := result[key]
				r.MerchantID = t.MerchantID
				r.Date = t.Date
				r.Gross += int64(t.Amount)
				r.Fee += int64(t.Fee)
				r.Net += int64(t.Amount) - int64(t.Fee)
				r.Count++

				result[key] = r
			}

			var output []AggregateResult
			for _, v := range result {
				output = append(output, v)
			}

			resultChan <- output
		}
	}
}
