package handlers

import (
	"github.com/ciwanridwan/indico-backend-assessment/internal/services"
	"github.com/gin-gonic/gin"
)

type CreateSettlementRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type JobHandler struct {
	Service           *services.JobService
	SettlementService *services.SettlementService
}

func NewJobHandler(s *services.JobService, settlementService *services.SettlementService) *JobHandler {
	return &JobHandler{Service: s, SettlementService: settlementService}
}

func (h *JobHandler) CreateSettlementJob(c *gin.Context) {
	var req CreateSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	total := 0
	jobID := h.Service.CreateJob(total)

	services.JobQueue <- services.Job{
		JobID: jobID,
		From:  req.From,
		To:    req.To,
	}

	c.JSON(202, gin.H{
		"job_id": jobID,
		"status": "QUEUED",
	})
}

func (h *JobHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")

	// update DB
	h.Service.JobRepo.Cancel(jobID)

	// trigger context cancel
	services.CancelJob(jobID)

	c.JSON(200, gin.H{
		"status": "CANCELLED",
	})
}

func (h *JobHandler) GetJob(c *gin.Context) {
	jobID := c.Param("id")

	job, err := h.Service.JobRepo.Get(jobID)
	if err != nil {
		c.JSON(404, gin.H{"error": "job not found"})
		return
	}

	// add download_url if done
	if job["status"] == "DONE" && job["file"] != "" {
		job["download_url"] = "/downloads/" + jobID + ".csv"
	}

	c.JSON(200, job)
}
