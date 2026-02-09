package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/ai-resume-matcher/internal/models"
)

var (
	ErrResumeNotFound = errors.New("resume not found")
)

type ResumeRepository struct {
	db *sql.DB
}

func NewResumeRepository(db *sql.DB) *ResumeRepository {
	return &ResumeRepository{db: db}
}

func (r *ResumeRepository) Create(ctx context.Context, resume *models.Resume) error {
	query := `
		INSERT INTO resumes (id, user_id, file_name, file_type, raw_text, parsed_data, embedding, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	
	resume.ID = uuid.New()
	resume.CreatedAt = time.Now()
	resume.UpdatedAt = time.Now()

	parsedDataJSON, _ := json.Marshal(resume.ParsedData)
	embeddingJSON, _ := json.Marshal(resume.Embedding)

	_, err := r.db.ExecContext(ctx, query,
		resume.ID,
		resume.UserID,
		resume.FileName,
		resume.FileType,
		resume.RawText,
		parsedDataJSON,
		embeddingJSON,
		resume.CreatedAt,
		resume.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create resume: %w", err)
	}

	return nil
}

func (r *ResumeRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Resume, error) {
	query := `
		SELECT id, user_id, file_name, file_type, raw_text, parsed_data, embedding, created_at, updated_at
		FROM resumes WHERE id = $1
	`

	resume := &models.Resume{}
	var parsedDataJSON, embeddingJSON []byte
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&resume.ID,
		&resume.UserID,
		&resume.FileName,
		&resume.FileType,
		&resume.RawText,
		&parsedDataJSON,
		&embeddingJSON,
		&resume.CreatedAt,
		&resume.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrResumeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get resume: %w", err)
	}

	if parsedDataJSON != nil {
		resume.ParsedData = &models.ResumeData{}
		json.Unmarshal(parsedDataJSON, resume.ParsedData)
	}
	if embeddingJSON != nil {
		json.Unmarshal(embeddingJSON, &resume.Embedding)
	}

	return resume, nil
}

func (r *ResumeRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Resume, error) {
	query := `
		SELECT id, user_id, file_name, file_type, raw_text, parsed_data, created_at, updated_at
		FROM resumes WHERE user_id = $1 ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resumes: %w", err)
	}
	defer rows.Close()

	var resumes []*models.Resume
	for rows.Next() {
		resume := &models.Resume{}
		var parsedDataJSON []byte
		
		err := rows.Scan(
			&resume.ID,
			&resume.UserID,
			&resume.FileName,
			&resume.FileType,
			&resume.RawText,
			&parsedDataJSON,
			&resume.CreatedAt,
			&resume.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan resume: %w", err)
		}

		if parsedDataJSON != nil {
			resume.ParsedData = &models.ResumeData{}
			json.Unmarshal(parsedDataJSON, resume.ParsedData)
		}

		resumes = append(resumes, resume)
	}

	return resumes, nil
}

func (r *ResumeRepository) Update(ctx context.Context, resume *models.Resume) error {
	query := `
		UPDATE resumes 
		SET parsed_data = $1, embedding = $2, updated_at = $3
		WHERE id = $4
	`
	
	resume.UpdatedAt = time.Now()

	parsedDataJSON, _ := json.Marshal(resume.ParsedData)
	embeddingJSON, _ := json.Marshal(resume.Embedding)

	result, err := r.db.ExecContext(ctx, query, parsedDataJSON, embeddingJSON, resume.UpdatedAt, resume.ID)
	if err != nil {
		return fmt.Errorf("failed to update resume: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrResumeNotFound
	}

	return nil
}

func (r *ResumeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM resumes WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete resume: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrResumeNotFound
	}

	return nil
}

func (r *ResumeRepository) BelongsToUser(ctx context.Context, resumeID, userID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM resumes WHERE id = $1 AND user_id = $2)`
	
	var exists bool
	err := r.db.QueryRowContext(ctx, query, resumeID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check resume ownership: %w", err)
	}

	return exists, nil
}
