package services

import "log"

func StartJobWorkers(workerCount int, settlementService *SettlementService) {
	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			log.Printf("Job worker %d started\n", workerID)

			for job := range JobQueue {
				log.Printf("Worker %d processing job %s\n", workerID, job.JobID)

				settlementService.Run(job.JobID, job.From, job.To)
			}
		}(i)
	}
}
