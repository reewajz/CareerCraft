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
	ErrJobNotFound = errors.New("job not found")
)

type JobRepository struct {
	db *sql.DB
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) Create(ctx context.Context, job *models.JobDescription) error {
	query := `
		INSERT INTO job_descriptions (id, user_id, title, company, location, raw_text, parsed_data, embedding, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	
	job.ID = uuid.New()
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()

	parsedDataJSON, _ := json.Marshal(job.ParsedData)
	embeddingJSON, _ := json.Marshal(job.Embedding)

	_, err := r.db.ExecContext(ctx, query,
		job.ID,
		job.UserID,
		job.Title,
		job.Company,
		job.Location,
		job.RawText,
		parsedDataJSON,
		embeddingJSON,
		job.CreatedAt,
		job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}

	return nil
}

func (r *JobRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.JobDescription, error) {
	query := `
		SELECT id, user_id, title, company, location, raw_text, parsed_data, embedding, created_at, updated_at
		FROM job_descriptions WHERE id = $1
	`

	job := &models.JobDescription{}
	var parsedDataJSON, embeddingJSON []byte
	var company, location sql.NullString
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&job.ID,
		&job.UserID,
		&job.Title,
		&company,
		&location,
		&job.RawText,
		&parsedDataJSON,
		&embeddingJSON,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrJobNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	job.Company = company.String
	job.Location = location.String

	if parsedDataJSON != nil {
		job.ParsedData = &models.JobData{}
		json.Unmarshal(parsedDataJSON, job.ParsedData)
	}
	if embeddingJSON != nil {
		json.Unmarshal(embeddingJSON, &job.Embedding)
	}

	return job, nil
}

func (r *JobRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.JobDescription, error) {
	query := `
		SELECT id, user_id, title, company, location, raw_text, parsed_data, created_at, updated_at
		FROM job_descriptions WHERE user_id = $1 ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*models.JobDescription
	for rows.Next() {
		job := &models.JobDescription{}
		var parsedDataJSON []byte
		var company, location sql.NullString
		
		err := rows.Scan(
			&job.ID,
			&job.UserID,
			&job.Title,
			&company,
			&location,
			&job.RawText,
			&parsedDataJSON,
			&job.CreatedAt,
			&job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}

		job.Company = company.String
		job.Location = location.String

		if parsedDataJSON != nil {
			job.ParsedData = &models.JobData{}
			json.Unmarshal(parsedDataJSON, job.ParsedData)
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (r *JobRepository) Update(ctx context.Context, job *models.JobDescription) error {
	query := `
		UPDATE job_descriptions 
		SET title = $1, company = $2, location = $3, parsed_data = $4, embedding = $5, updated_at = $6
		WHERE id = $7
	`
	
	job.UpdatedAt = time.Now()

	parsedDataJSON, _ := json.Marshal(job.ParsedData)
	embeddingJSON, _ := json.Marshal(job.Embedding)

	result, err := r.db.ExecContext(ctx, query, 
		job.Title, 
		job.Company, 
		job.Location, 
		parsedDataJSON, 
		embeddingJSON, 
		job.UpdatedAt, 
		job.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (r *JobRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM job_descriptions WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (r *JobRepository) BelongsToUser(ctx context.Context, jobID, userID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM job_descriptions WHERE id = $1 AND user_id = $2)`
	
	var exists bool
	err := r.db.QueryRowContext(ctx, query, jobID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check job ownership: %w", err)
	}

	return exists, nil
}
