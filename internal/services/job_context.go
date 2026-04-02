package services

import (
	"context"
	"sync"
)

var (
	jobCancelMap = make(map[string]context.CancelFunc)
	mu           sync.Mutex
)

func RegisterJob(jobID string, cancel context.CancelFunc) {
	mu.Lock()
	defer mu.Unlock()
	jobCancelMap[jobID] = cancel
}

func CancelJob(jobID string) {
	mu.Lock()
	defer mu.Unlock()

	if cancel, ok := jobCancelMap[jobID]; ok {
		cancel()
		delete(jobCancelMap, jobID)
	}
}
