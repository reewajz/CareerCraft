package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
	"github.com/yourusername/ai-resume-matcher/internal/services"
)

type MatchHandler struct {
	matchService *services.MatchService
}

func NewMatchHandler(matchService *services.MatchService) *MatchHandler {
	return &MatchHandler{
		matchService: matchService,
	}
}

type CreateMatchRequest struct {
	ResumeID uuid.UUID `json:"resume_id" binding:"required"`
	JobID    uuid.UUID `json:"job_id"`
	// For creating job inline
	JobTitle       string `json:"job_title"`
	JobCompany     string `json:"job_company"`
	JobLocation    string `json:"job_location"`
	JobDescription string `json:"job_description"`
}

func (h *MatchHandler) CreateMatch(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	userOpenAIKey := c.GetHeader("X-OpenAI-Key")

	var req CreateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var match *models.Match
	var err error

	// If job_id is provided, match with existing job
	if req.JobID != uuid.Nil {
		match, err = h.matchService.CreateMatch(c.Request.Context(), userID, req.ResumeID, req.JobID, userOpenAIKey)
	} else if req.JobDescription != "" {
		// Create new job and match
		var job *models.JobDescription
		match, job, err = h.matchService.MatchWithNewJob(
			c.Request.Context(),
			userID,
			req.ResumeID,
			req.JobTitle,
			req.JobCompany,
			req.JobLocation,
			req.JobDescription,
			userOpenAIKey,
		)
		if err == nil {
			c.JSON(http.StatusCreated, gin.H{
				"match": match,
				"job":   job,
			})
			return
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Either job_id or job_description is required"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"match": match,
	})
}

func (h *MatchHandler) List(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	matches, err := h.matchService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list matches"})
		return
	}

	if matches == nil {
		matches = []*models.Match{}
	}

	c.JSON(http.StatusOK, gin.H{
		"matches": matches,
	})
}

func (h *MatchHandler) Get(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	matchID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
		return
	}

	match, err := h.matchService.Get(c.Request.Context(), matchID, userID)
	if err != nil {
		if err == repository.ErrMatchNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Match not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get match"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"match": match,
	})
}

func (h *MatchHandler) Delete(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	matchID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
		return
	}

	if err := h.matchService.Delete(c.Request.Context(), matchID, userID); err != nil {
		if err == repository.ErrMatchNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Match not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete match"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Match deleted"})
}
