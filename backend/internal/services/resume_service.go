package services

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
)

type ResumeService struct {
	repo          *repository.ResumeRepository
	parserService *ParserService
	aiService     *AIService
}

func NewResumeService(repo *repository.ResumeRepository, parserService *ParserService, aiService *AIService) *ResumeService {
	return &ResumeService{
		repo:          repo,
		parserService: parserService,
		aiService:     aiService,
	}
}

// UploadAndAnalyze handles resume upload, parsing, and AI analysis
func (s *ResumeService) UploadAndAnalyze(ctx context.Context, userID uuid.UUID, file *multipart.FileHeader, userOpenAIKey string) (*models.Resume, error) {
	// Validate file type
	ext := strings.ToLower(filepath.Ext(file.Filename))
	validExts := map[string]bool{".pdf": true, ".docx": true, ".doc": true, ".txt": true}
	if !validExts[ext] {
		return nil, fmt.Errorf("unsupported file type: %s. Please upload PDF, DOCX, DOC, or TXT", ext)
	}

	// Parse file to extract text
	rawText, err := s.parserService.ParseFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}

	if strings.TrimSpace(rawText) == "" {
		return nil, fmt.Errorf("could not extract text from file. Please ensure the file contains readable text")
	}

	// Create resume record
	resume := &models.Resume{
		UserID:   userID,
		FileName: file.Filename,
		FileType: strings.TrimPrefix(ext, "."),
		RawText:  rawText,
	}

	// AI analysis
	parsedData, err := s.aiService.AnalyzeResume(ctx, userOpenAIKey, rawText)
	if err != nil {
		// Log error but don't fail - store resume without analysis
		fmt.Printf("AI analysis failed: %v\n", err)
	} else {
		resume.ParsedData = parsedData
	}

	// Generate embedding for semantic matching
	embedding, err := s.aiService.GenerateEmbedding(ctx, userOpenAIKey, rawText)
	if err != nil {
		fmt.Printf("Embedding generation failed: %v\n", err)
	} else {
		resume.Embedding = embedding
	}

	// Save to database
	if err := s.repo.Create(ctx, resume); err != nil {
		return nil, fmt.Errorf("failed to save resume: %w", err)
	}

	return resume, nil
}

// Get retrieves a resume by ID
func (s *ResumeService) Get(ctx context.Context, resumeID, userID uuid.UUID) (*models.Resume, error) {
	// Check ownership
	belongs, err := s.repo.BelongsToUser(ctx, resumeID, userID)
	if err != nil {
		return nil, err
	}
	if !belongs {
		return nil, repository.ErrResumeNotFound
	}

	return s.repo.GetByID(ctx, resumeID)
}

// List retrieves all resumes for a user
func (s *ResumeService) List(ctx context.Context, userID uuid.UUID) ([]*models.Resume, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// Delete removes a resume
func (s *ResumeService) Delete(ctx context.Context, resumeID, userID uuid.UUID) error {
	// Check ownership
	belongs, err := s.repo.BelongsToUser(ctx, resumeID, userID)
	if err != nil {
		return err
	}
	if !belongs {
		return repository.ErrResumeNotFound
	}

	return s.repo.Delete(ctx, resumeID)
}

// ReanalyzeResume re-runs AI analysis on an existing resume
func (s *ResumeService) ReanalyzeResume(ctx context.Context, resumeID, userID uuid.UUID, userOpenAIKey string) (*models.Resume, error) {
	resume, err := s.Get(ctx, resumeID, userID)
	if err != nil {
		return nil, err
	}

	// Re-run AI analysis
	parsedData, err := s.aiService.AnalyzeResume(ctx, userOpenAIKey, resume.RawText)
	if err != nil {
		return nil, fmt.Errorf("AI analysis failed: %w", err)
	}
	resume.ParsedData = parsedData

	// Re-generate embedding
	embedding, err := s.aiService.GenerateEmbedding(ctx, userOpenAIKey, resume.RawText)
	if err == nil {
		resume.Embedding = embedding
	}

	// Update in database
	if err := s.repo.Update(ctx, resume); err != nil {
		return nil, err
	}

	return resume, nil
}
