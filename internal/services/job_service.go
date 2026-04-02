package services

import (
	"github.com/ciwanridwan/indico-backend-assessment/internal/repositories"
	"github.com/google/uuid"
)

type JobService struct {
	JobRepo *repositories.JobRepository
}

func NewJobService(r *repositories.JobRepository) *JobService {
	return &JobService{JobRepo: r}
}

func (s *JobService) CreateJob(total int) string {
	jobID := uuid.New().String()

	s.JobRepo.Create(jobID, 0)

	return jobID
}
