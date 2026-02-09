package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
)

type JobService struct {
	repo      *repository.JobRepository
	aiService *AIService
}

func NewJobService(repo *repository.JobRepository, aiService *AIService) *JobService {
	return &JobService{
		repo:      repo,
		aiService: aiService,
	}
}

// CreateAndAnalyze creates a job description and analyzes it
func (s *JobService) CreateAndAnalyze(ctx context.Context, userID uuid.UUID, title, company, location, rawText string, userOpenAIKey string) (*models.JobDescription, error) {
	// Validate input
	rawText = strings.TrimSpace(rawText)
	if len(rawText) < 50 {
		return nil, fmt.Errorf("job description too short. Please provide more details")
	}

	// Create job record
	job := &models.JobDescription{
		UserID:   userID,
		Title:    title,
		Company:  company,
		Location: location,
		RawText:  rawText,
	}

	// AI analysis
	parsedData, err := s.aiService.AnalyzeJob(ctx, userOpenAIKey, rawText)
	if err != nil {
		fmt.Printf("AI job analysis failed: %v\n", err)
	} else {
		job.ParsedData = parsedData
		// Use parsed title/company if not provided
		if job.Title == "" && parsedData.Title != "" {
			job.Title = parsedData.Title
		}
		if job.Company == "" && parsedData.Company != "" {
			job.Company = parsedData.Company
		}
		if job.Location == "" && parsedData.Location != "" {
			job.Location = parsedData.Location
		}
	}

	// Ensure we have a title
	if job.Title == "" {
		job.Title = "Untitled Position"
	}

	// Generate embedding
	embedding, err := s.aiService.GenerateEmbedding(ctx, userOpenAIKey, rawText)
	if err != nil {
		fmt.Printf("Job embedding failed: %v\n", err)
	} else {
		job.Embedding = embedding
	}

	// Save to database
	if err := s.repo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	return job, nil
}

// Get retrieves a job by ID
func (s *JobService) Get(ctx context.Context, jobID, userID uuid.UUID) (*models.JobDescription, error) {
	belongs, err := s.repo.BelongsToUser(ctx, jobID, userID)
	if err != nil {
		return nil, err
	}
	if !belongs {
		return nil, repository.ErrJobNotFound
	}

	return s.repo.GetByID(ctx, jobID)
}

// List retrieves all jobs for a user
func (s *JobService) List(ctx context.Context, userID uuid.UUID) ([]*models.JobDescription, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// Delete removes a job
func (s *JobService) Delete(ctx context.Context, jobID, userID uuid.UUID) error {
	belongs, err := s.repo.BelongsToUser(ctx, jobID, userID)
	if err != nil {
		return err
	}
	if !belongs {
		return repository.ErrJobNotFound
	}

	return s.repo.Delete(ctx, jobID)
}
