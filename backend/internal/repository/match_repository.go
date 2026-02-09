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
	ErrMatchNotFound      = errors.New("match not found")
	ErrMatchAlreadyExists = errors.New("match already exists")
)

type MatchRepository struct {
	db *sql.DB
}

func NewMatchRepository(db *sql.DB) *MatchRepository {
	return &MatchRepository{db: db}
}

func (r *MatchRepository) Create(ctx context.Context, match *models.Match) error {
	query := `
		INSERT INTO matches (id, user_id, resume_id, job_id, score, analysis, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	
	match.ID = uuid.New()
	match.CreatedAt = time.Now()

	analysisJSON, _ := json.Marshal(match.Analysis)

	_, err := r.db.ExecContext(ctx, query,
		match.ID,
		match.UserID,
		match.ResumeID,
		match.JobID,
		match.Score,
		analysisJSON,
		match.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create match: %w", err)
	}

	return nil
}

func (r *MatchRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Match, error) {
	query := `
		SELECT id, user_id, resume_id, job_id, score, analysis, created_at
		FROM matches WHERE id = $1
	`

	match := &models.Match{}
	var analysisJSON []byte
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&match.ID,
		&match.UserID,
		&match.ResumeID,
		&match.JobID,
		&match.Score,
		&analysisJSON,
		&match.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrMatchNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get match: %w", err)
	}

	if analysisJSON != nil {
		match.Analysis = &models.MatchResult{}
		json.Unmarshal(analysisJSON, match.Analysis)
	}

	return match, nil
}

func (r *MatchRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Match, error) {
	query := `
		SELECT m.id, m.user_id, m.resume_id, m.job_id, m.score, m.analysis, m.created_at,
			   r.file_name, j.title, j.company
		FROM matches m
		JOIN resumes r ON m.resume_id = r.id
		JOIN job_descriptions j ON m.job_id = j.id
		WHERE m.user_id = $1 
		ORDER BY m.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get matches: %w", err)
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		match := &models.Match{}
		var analysisJSON []byte
		var resumeFileName, jobTitle string
		var jobCompany sql.NullString
		
		err := rows.Scan(
			&match.ID,
			&match.UserID,
			&match.ResumeID,
			&match.JobID,
			&match.Score,
			&analysisJSON,
			&match.CreatedAt,
			&resumeFileName,
			&jobTitle,
			&jobCompany,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan match: %w", err)
		}

		if analysisJSON != nil {
			match.Analysis = &models.MatchResult{}
			json.Unmarshal(analysisJSON, match.Analysis)
		}

		matches = append(matches, match)
	}

	return matches, nil
}

func (r *MatchRepository) GetByResumeAndJob(ctx context.Context, resumeID, jobID uuid.UUID) (*models.Match, error) {
	query := `
		SELECT id, user_id, resume_id, job_id, score, analysis, created_at
		FROM matches WHERE resume_id = $1 AND job_id = $2
	`

	match := &models.Match{}
	var analysisJSON []byte
	
	err := r.db.QueryRowContext(ctx, query, resumeID, jobID).Scan(
		&match.ID,
		&match.UserID,
		&match.ResumeID,
		&match.JobID,
		&match.Score,
		&analysisJSON,
		&match.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrMatchNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get match: %w", err)
	}

	if analysisJSON != nil {
		match.Analysis = &models.MatchResult{}
		json.Unmarshal(analysisJSON, match.Analysis)
	}

	return match, nil
}

func (r *MatchRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM matches WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete match: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrMatchNotFound
	}

	return nil
}

func (r *MatchRepository) BelongsToUser(ctx context.Context, matchID, userID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM matches WHERE id = $1 AND user_id = $2)`
	
	var exists bool
	err := r.db.QueryRowContext(ctx, query, matchID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check match ownership: %w", err)
	}

	return exists, nil
}
