package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
	"github.com/yourusername/ai-resume-matcher/internal/services"
)

type JobHandler struct {
	jobService *services.JobService
}

func NewJobHandler(jobService *services.JobService) *JobHandler {
	return &JobHandler{
		jobService: jobService,
	}
}

type CreateJobRequest struct {
	Title       string `json:"title"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	Description string `json:"description" binding:"required,min=50"`
}

func (h *JobHandler) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	userOpenAIKey := c.GetHeader("X-OpenAI-Key")

	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.jobService.CreateAndAnalyze(
		c.Request.Context(),
		userID,
		req.Title,
		req.Company,
		req.Location,
		req.Description,
		userOpenAIKey,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"job": job,
	})
}

func (h *JobHandler) List(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	jobs, err := h.jobService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list jobs"})
		return
	}

	if jobs == nil {
		jobs = []*models.JobDescription{}
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs": jobs,
	})
}

func (h *JobHandler) Get(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job ID"})
		return
	}

	job, err := h.jobService.Get(c.Request.Context(), jobID, userID)
	if err != nil {
		if err == repository.ErrJobNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get job"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"job": job,
	})
}

func (h *JobHandler) Delete(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job ID"})
		return
	}

	if err := h.jobService.Delete(c.Request.Context(), jobID, userID); err != nil {
		if err == repository.ErrJobNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete job"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Job deleted"})
}
