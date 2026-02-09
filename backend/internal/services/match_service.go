package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
)

type MatchService struct {
	repo          *repository.MatchRepository
	aiService     *AIService
	resumeService *ResumeService
	jobService    *JobService
}

func NewMatchService(
	repo *repository.MatchRepository,
	aiService *AIService,
	resumeService *ResumeService,
	jobService *JobService,
) *MatchService {
	return &MatchService{
		repo:          repo,
		aiService:     aiService,
		resumeService: resumeService,
		jobService:    jobService,
	}
}

// CreateMatch generates a match analysis between a resume and job
func (s *MatchService) CreateMatch(ctx context.Context, userID, resumeID, jobID uuid.UUID, userOpenAIKey string) (*models.Match, error) {
	// Check if match already exists
	existing, err := s.repo.GetByResumeAndJob(ctx, resumeID, jobID)
	if err == nil && existing != nil {
		return existing, nil // Return existing match
	}

	// Get resume
	resume, err := s.resumeService.Get(ctx, resumeID, userID)
	if err != nil {
		return nil, fmt.Errorf("resume not found: %w", err)
	}

	// Get job
	job, err := s.jobService.Get(ctx, jobID, userID)
	if err != nil {
		return nil, fmt.Errorf("job not found: %w", err)
	}

	// Ensure both have parsed data
	if resume.ParsedData == nil {
		return nil, fmt.Errorf("resume has not been analyzed. Please re-upload or wait for analysis")
	}
	if job.ParsedData == nil {
		return nil, fmt.Errorf("job has not been analyzed. Please try again")
	}

	// Calculate semantic similarity score
	semanticScore := s.aiService.CalculateSemanticScore(resume.Embedding, job.Embedding)

	// Generate detailed match analysis using AI
	matchResult, err := s.aiService.GenerateMatchAnalysis(ctx, userOpenAIKey, resume.ParsedData, job.ParsedData, semanticScore)
	if err != nil {
		return nil, fmt.Errorf("failed to generate match analysis: %w", err)
	}

	// Create match record
	match := &models.Match{
		UserID:   userID,
		ResumeID: resumeID,
		JobID:    jobID,
		Score:    matchResult.OverallScore,
		Analysis: matchResult,
	}

	// Save to database
	if err := s.repo.Create(ctx, match); err != nil {
		return nil, fmt.Errorf("failed to save match: %w", err)
	}

	return match, nil
}

// Get retrieves a match by ID
func (s *MatchService) Get(ctx context.Context, matchID, userID uuid.UUID) (*models.Match, error) {
	belongs, err := s.repo.BelongsToUser(ctx, matchID, userID)
	if err != nil {
		return nil, err
	}
	if !belongs {
		return nil, repository.ErrMatchNotFound
	}

	return s.repo.GetByID(ctx, matchID)
}

// List retrieves all matches for a user
func (s *MatchService) List(ctx context.Context, userID uuid.UUID) ([]*models.Match, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// Delete removes a match
func (s *MatchService) Delete(ctx context.Context, matchID, userID uuid.UUID) error {
	belongs, err := s.repo.BelongsToUser(ctx, matchID, userID)
	if err != nil {
		return err
	}
	if !belongs {
		return repository.ErrMatchNotFound
	}

	return s.repo.Delete(ctx, matchID)
}

// MatchWithNewJob creates a job and immediately matches it with a resume
func (s *MatchService) MatchWithNewJob(ctx context.Context, userID, resumeID uuid.UUID, title, company, location, jobText string, userOpenAIKey string) (*models.Match, *models.JobDescription, error) {
	// Create and analyze the job
	job, err := s.jobService.CreateAndAnalyze(ctx, userID, title, company, location, jobText, userOpenAIKey)
	if err != nil {
		return nil, nil, err
	}

	// Create match
	match, err := s.CreateMatch(ctx, userID, resumeID, job.ID, userOpenAIKey)
	if err != nil {
		return nil, job, err
	}

	return match, job, nil
}
