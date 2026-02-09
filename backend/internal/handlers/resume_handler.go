package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
	"github.com/yourusername/ai-resume-matcher/internal/services"
)

type ResumeHandler struct {
	resumeService *services.ResumeService
}

func NewResumeHandler(resumeService *services.ResumeService) *ResumeHandler {
	return &ResumeHandler{
		resumeService: resumeService,
	}
}

func (h *ResumeHandler) Upload(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Check file size (max 10MB)
	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File too large. Maximum size is 10MB"})
		return
	}

	// Get user's OpenAI key from context if available
	userOpenAIKey := c.GetHeader("X-OpenAI-Key")

	resume, err := h.resumeService.UploadAndAnalyze(c.Request.Context(), userID, file, userOpenAIKey)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"resume": resume,
	})
}

func (h *ResumeHandler) List(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	resumes, err := h.resumeService.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list resumes"})
		return
	}

	// Return empty array instead of null
	if resumes == nil {
		resumes = []*models.Resume{}
	}

	c.JSON(http.StatusOK, gin.H{
		"resumes": resumes,
	})
}

func (h *ResumeHandler) Get(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	resumeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resume ID"})
		return
	}

	resume, err := h.resumeService.Get(c.Request.Context(), resumeID, userID)
	if err != nil {
		if err == repository.ErrResumeNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Resume not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get resume"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resume": resume,
	})
}

func (h *ResumeHandler) Delete(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	resumeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resume ID"})
		return
	}

	if err := h.resumeService.Delete(c.Request.Context(), resumeID, userID); err != nil {
		if err == repository.ErrResumeNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Resume not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete resume"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Resume deleted"})
}

func (h *ResumeHandler) GetAnalysis(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	userOpenAIKey := c.GetHeader("X-OpenAI-Key")

	resumeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resume ID"})
		return
	}

	// Re-analyze resume
	resume, err := h.resumeService.ReanalyzeResume(c.Request.Context(), resumeID, userID, userOpenAIKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"resume": resume,
	})
}
