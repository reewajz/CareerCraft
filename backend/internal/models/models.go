package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// JSON helper type for PostgreSQL JSONB columns
type JSON map[string]interface{}

func (j JSON) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

// StringSlice helper for PostgreSQL array columns
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, s)
}

// User represents a registered user
type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	PasswordHash string     `json:"-" db:"password_hash"`
	Name         string     `json:"name" db:"name"`
	Provider     string     `json:"provider" db:"provider"` // local, google, github
	ProviderID   string     `json:"-" db:"provider_id"`
	AvatarURL    string     `json:"avatar_url" db:"avatar_url"`
	OpenAIKey    string     `json:"-" db:"openai_key"` // User's own OpenAI key (encrypted)
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Resume represents an uploaded resume
type Resume struct {
	ID           uuid.UUID    `json:"id" db:"id"`
	UserID       uuid.UUID    `json:"user_id" db:"user_id"`
	FileName     string       `json:"file_name" db:"file_name"`
	FileType     string       `json:"file_type" db:"file_type"` // pdf, docx
	RawText      string       `json:"raw_text" db:"raw_text"`
	ParsedData   *ResumeData  `json:"parsed_data" db:"parsed_data"`
	Embedding    []float64    `json:"-" db:"embedding"` // Vector embedding
	CreatedAt    time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
}

// ResumeData represents structured resume information
type ResumeData struct {
	Name           string       `json:"name"`
	Email          string       `json:"email"`
	Phone          string       `json:"phone"`
	Location       string       `json:"location"`
	Summary        string       `json:"summary"`
	Skills         []Skill      `json:"skills"`
	Experience     []Experience `json:"experience"`
	Education      []Education  `json:"education"`
	Certifications []string     `json:"certifications"`
	TotalYearsExp  float64      `json:"total_years_experience"`
}

func (r *ResumeData) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, r)
}

func (r ResumeData) Value() (driver.Value, error) {
	return json.Marshal(r)
}

type Skill struct {
	Name        string `json:"name"`
	Category    string `json:"category"` // technical, soft, tool, language
	Proficiency string `json:"proficiency"` // beginner, intermediate, advanced, expert
}

type Experience struct {
	Company     string   `json:"company"`
	Title       string   `json:"title"`
	Location    string   `json:"location"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"` // "Present" if current
	Description string   `json:"description"`
	Highlights  []string `json:"highlights"`
}

type Education struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree"`
	Field       string `json:"field"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	GPA         string `json:"gpa,omitempty"`
}

// JobDescription represents a job posting
type JobDescription struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	Title        string    `json:"title" db:"title"`
	Company      string    `json:"company" db:"company"`
	Location     string    `json:"location" db:"location"`
	RawText      string    `json:"raw_text" db:"raw_text"`
	ParsedData   *JobData  `json:"parsed_data" db:"parsed_data"`
	Embedding    []float64 `json:"-" db:"embedding"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// JobData represents structured job information
type JobData struct {
	Title           string        `json:"title"`
	Company         string        `json:"company"`
	Location        string        `json:"location"`
	JobType         string        `json:"job_type"` // full-time, part-time, contract
	Remote          string        `json:"remote"`   // remote, hybrid, onsite
	Summary         string        `json:"summary"`
	RequiredSkills  []JobSkill    `json:"required_skills"`
	PreferredSkills []JobSkill    `json:"preferred_skills"`
	Requirements    []Requirement `json:"requirements"`
	Responsibilities []string     `json:"responsibilities"`
	Benefits        []string      `json:"benefits"`
	SalaryRange     string        `json:"salary_range,omitempty"`
	MinYearsExp     float64       `json:"min_years_experience"`
}

func (j *JobData) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

func (j JobData) Value() (driver.Value, error) {
	return json.Marshal(j)
}

type JobSkill struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	Importance string `json:"importance"` // must-have, nice-to-have
}

type Requirement struct {
	Description string `json:"description"`
	Type        string `json:"type"` // education, experience, certification, skill
	Required    bool   `json:"required"`
}

// Match represents a resume-job match analysis
type Match struct {
	ID          uuid.UUID    `json:"id" db:"id"`
	UserID      uuid.UUID    `json:"user_id" db:"user_id"`
	ResumeID    uuid.UUID    `json:"resume_id" db:"resume_id"`
	JobID       uuid.UUID    `json:"job_id" db:"job_id"`
	Score       int          `json:"score" db:"score"` // 0-100
	Analysis    *MatchResult `json:"analysis" db:"analysis"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
}

// MatchResult contains the detailed match analysis
type MatchResult struct {
	OverallScore     int                `json:"overall_score"`
	ScoreBreakdown   ScoreBreakdown     `json:"score_breakdown"`
	MatchingSkills   []MatchedSkill     `json:"matching_skills"`
	MissingSkills    []MissingSkill     `json:"missing_skills"`
	ExperienceGaps   []ExperienceGap    `json:"experience_gaps"`
	Strengths        []string           `json:"strengths"`
	Improvements     []Improvement      `json:"improvements"`
	Summary          string             `json:"summary"`
	Recommendation   string             `json:"recommendation"`
}

func (m *MatchResult) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, m)
}

func (m MatchResult) Value() (driver.Value, error) {
	return json.Marshal(m)
}

type ScoreBreakdown struct {
	SkillMatch       int `json:"skill_match"`        // 0-100
	ExperienceMatch  int `json:"experience_match"`   // 0-100
	EducationMatch   int `json:"education_match"`    // 0-100
	SemanticMatch    int `json:"semantic_match"`     // 0-100
}

type MatchedSkill struct {
	Skill           string `json:"skill"`
	ResumeEvidence  string `json:"resume_evidence"`
	JobRequirement  string `json:"job_requirement"`
	MatchStrength   string `json:"match_strength"` // strong, moderate, weak
}

type MissingSkill struct {
	Skill           string `json:"skill"`
	Importance      string `json:"importance"` // critical, important, nice-to-have
	Suggestion      string `json:"suggestion"` // How to acquire or demonstrate
}

type ExperienceGap struct {
	Requirement     string `json:"requirement"`
	CurrentState    string `json:"current_state"`
	GapSeverity     string `json:"gap_severity"` // major, minor, negligible
	Suggestion      string `json:"suggestion"`
}

type Improvement struct {
	Area            string `json:"area"`
	CurrentIssue    string `json:"current_issue"`
	Suggestion      string `json:"suggestion"`
	Impact          string `json:"impact"` // high, medium, low
	Example         string `json:"example,omitempty"`
}
