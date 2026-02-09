package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/yourusername/ai-resume-matcher/internal/config"
	"github.com/yourusername/ai-resume-matcher/internal/models"
)

// AI Prompts - These are the exact prompts used for each AI task
const (
	// ResumeAnalysisPrompt extracts structured data from resume text
	ResumeAnalysisPrompt = `You are an expert resume parser. Analyze the following resume text and extract structured information.

RESUME TEXT:
"""
%s
"""

Extract the following information and return ONLY valid JSON (no markdown, no explanation):

{
  "name": "Full name of the candidate",
  "email": "Email address if found, or empty string",
  "phone": "Phone number if found, or empty string",
  "location": "City, State/Country if found, or empty string",
  "summary": "Professional summary or objective (2-3 sentences max)",
  "skills": [
    {
      "name": "Skill name",
      "category": "technical|soft|tool|language",
      "proficiency": "beginner|intermediate|advanced|expert"
    }
  ],
  "experience": [
    {
      "company": "Company name",
      "title": "Job title",
      "location": "Location if available",
      "start_date": "YYYY-MM or YYYY",
      "end_date": "YYYY-MM or YYYY or Present",
      "description": "Brief role description",
      "highlights": ["Key achievement 1", "Key achievement 2"]
    }
  ],
  "education": [
    {
      "institution": "School/University name",
      "degree": "Degree type (BS, MS, PhD, etc.)",
      "field": "Field of study",
      "start_date": "YYYY",
      "end_date": "YYYY",
      "gpa": "GPA if mentioned"
    }
  ],
  "certifications": ["Certification 1", "Certification 2"],
  "total_years_experience": 0.0
}

Rules:
1. Calculate total_years_experience by summing up all work experiences
2. For skills, infer proficiency from context (years used, project complexity)
3. Categorize skills accurately: programming languages as "technical", communication as "soft", specific tools (Docker, AWS) as "tool"
4. If information is not found, use empty string or empty array
5. Return ONLY the JSON object, no other text`

	// JobAnalysisPrompt extracts structured data from job description
	JobAnalysisPrompt = `You are an expert job description analyzer. Parse the following job description and extract structured information.

JOB DESCRIPTION:
"""
%s
"""

Extract the following information and return ONLY valid JSON (no markdown, no explanation):

{
  "title": "Job title",
  "company": "Company name if mentioned",
  "location": "Location if mentioned",
  "job_type": "full-time|part-time|contract|internship",
  "remote": "remote|hybrid|onsite|not-specified",
  "summary": "Brief job summary (2-3 sentences)",
  "required_skills": [
    {
      "name": "Skill name",
      "category": "technical|soft|tool|language",
      "importance": "must-have|nice-to-have"
    }
  ],
  "preferred_skills": [
    {
      "name": "Skill name",
      "category": "technical|soft|tool|language",
      "importance": "nice-to-have"
    }
  ],
  "requirements": [
    {
      "description": "Requirement description",
      "type": "education|experience|certification|skill",
      "required": true
    }
  ],
  "responsibilities": ["Responsibility 1", "Responsibility 2"],
  "benefits": ["Benefit 1", "Benefit 2"],
  "salary_range": "Salary range if mentioned",
  "min_years_experience": 0.0
}

Rules:
1. Distinguish between required_skills (must-have) and preferred_skills (nice-to-have)
2. Parse years of experience requirements into min_years_experience
3. Identify educational requirements in the requirements array
4. If information is not explicitly stated, use reasonable defaults or empty values
5. Return ONLY the JSON object, no other text`

	// MatchAnalysisPrompt performs detailed matching between resume and job
	MatchAnalysisPrompt = `You are an expert career advisor and resume analyst. Analyze how well a candidate matches a job position and provide actionable feedback.

RESUME DATA:
"""
%s
"""

JOB DATA:
"""
%s
"""

SEMANTIC SIMILARITY SCORE: %d/100 (pre-calculated based on text embeddings)

Perform a detailed analysis and return ONLY valid JSON (no markdown, no explanation):

{
  "overall_score": 0,
  "score_breakdown": {
    "skill_match": 0,
    "experience_match": 0,
    "education_match": 0,
    "semantic_match": %d
  },
  "matching_skills": [
    {
      "skill": "Skill name",
      "resume_evidence": "Where/how this skill appears in the resume",
      "job_requirement": "How this skill is required in the job",
      "match_strength": "strong|moderate|weak"
    }
  ],
  "missing_skills": [
    {
      "skill": "Missing skill name",
      "importance": "critical|important|nice-to-have",
      "suggestion": "How to acquire or demonstrate this skill"
    }
  ],
  "experience_gaps": [
    {
      "requirement": "Job requirement",
      "current_state": "Candidate's current experience",
      "gap_severity": "major|minor|negligible",
      "suggestion": "How to address this gap"
    }
  ],
  "strengths": [
    "Strength 1 - specific to this job match",
    "Strength 2"
  ],
  "improvements": [
    {
      "area": "Resume section or skill area",
      "current_issue": "What's missing or could be better",
      "suggestion": "Specific actionable improvement",
      "impact": "high|medium|low",
      "example": "Example of improved text if applicable"
    }
  ],
  "summary": "2-3 sentence plain English summary of the match, highlighting key points",
  "recommendation": "A clear recommendation: 'Strong match - Apply with confidence', 'Good match - Consider these improvements first', 'Moderate match - Significant gaps to address', or 'Weak match - Consider skill development'"
}

Scoring Guidelines:
1. overall_score: Weighted average (Skills 40%%, Experience 30%%, Education 10%%, Semantic 20%%)
2. skill_match: Percentage of required skills the candidate has (0-100)
3. experience_match: How well experience aligns (years + relevance) (0-100)
4. education_match: Education requirement match (0-100)
5. Be honest but constructive - identify real gaps but provide actionable solutions
6. Focus on transferable skills when direct matches aren't found
7. Provide specific, actionable improvement suggestions
8. Write in plain English, avoid jargon
9. Return ONLY the JSON object, no other text`

	// EmbeddingTextPrompt prepares text for embedding generation
	EmbeddingTextPrompt = `Summarize the key qualifications, skills, and experience from this text for semantic matching:
%s`
)

type AIService struct {
	cfg        *config.Config
	httpClient *http.Client
}

func NewAIService(cfg *config.Config) *AIService {
	return &AIService{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// AIProvider represents an AI provider configuration
type AIProvider struct {
	BaseURL string
	APIKey  string
	Model   string
}

// getProvider returns the appropriate AI provider based on user settings
func (s *AIService) getProvider(userOpenAIKey string) AIProvider {
	// If user has their own OpenAI key, use it
	if userOpenAIKey != "" {
		return AIProvider{
			BaseURL: "https://api.openai.com/v1",
			APIKey:  userOpenAIKey,
			Model:   s.cfg.OpenAIModel,
		}
	}

	// Default to Groq (free tier)
	return AIProvider{
		BaseURL: "https://api.groq.com/openai/v1",
		APIKey:  s.cfg.GroqAPIKey,
		Model:   s.cfg.GroqModel,
	}
}

// ChatCompletion sends a chat completion request
func (s *AIService) ChatCompletion(ctx context.Context, userOpenAIKey, systemPrompt, userPrompt string) (string, error) {
	provider := s.getProvider(userOpenAIKey)

	if provider.APIKey == "" {
		return "", fmt.Errorf("no AI API key configured. Please add your OpenAI key in settings or configure GROQ_API_KEY")
	}

	requestBody := map[string]interface{}{
		"model": provider.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature":   0.1, // Low temperature for consistent JSON output
		"max_tokens":    4096,
		"response_format": map[string]string{"type": "json_object"},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", provider.BaseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+provider.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no response from AI")
	}

	return result.Choices[0].Message.Content, nil
}

// AnalyzeResume parses and analyzes a resume
func (s *AIService) AnalyzeResume(ctx context.Context, userOpenAIKey, resumeText string) (*models.ResumeData, error) {
	prompt := fmt.Sprintf(ResumeAnalysisPrompt, resumeText)

	response, err := s.ChatCompletion(ctx, userOpenAIKey, "You are a precise JSON generator. Return only valid JSON.", prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze resume: %w", err)
	}

	var resumeData models.ResumeData
	if err := json.Unmarshal([]byte(response), &resumeData); err != nil {
		return nil, fmt.Errorf("failed to parse resume analysis: %w", err)
	}

	return &resumeData, nil
}

// AnalyzeJob parses and analyzes a job description
func (s *AIService) AnalyzeJob(ctx context.Context, userOpenAIKey, jobText string) (*models.JobData, error) {
	prompt := fmt.Sprintf(JobAnalysisPrompt, jobText)

	response, err := s.ChatCompletion(ctx, userOpenAIKey, "You are a precise JSON generator. Return only valid JSON.", prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze job: %w", err)
	}

	var jobData models.JobData
	if err := json.Unmarshal([]byte(response), &jobData); err != nil {
		return nil, fmt.Errorf("failed to parse job analysis: %w", err)
	}

	return &jobData, nil
}

// GenerateMatchAnalysis creates a detailed match analysis
func (s *AIService) GenerateMatchAnalysis(ctx context.Context, userOpenAIKey string, resume *models.ResumeData, job *models.JobData, semanticScore int) (*models.MatchResult, error) {
	resumeJSON, _ := json.MarshalIndent(resume, "", "  ")
	jobJSON, _ := json.MarshalIndent(job, "", "  ")

	prompt := fmt.Sprintf(MatchAnalysisPrompt, string(resumeJSON), string(jobJSON), semanticScore, semanticScore)

	response, err := s.ChatCompletion(ctx, userOpenAIKey, "You are a precise JSON generator. Return only valid JSON.", prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate match analysis: %w", err)
	}

	var matchResult models.MatchResult
	if err := json.Unmarshal([]byte(response), &matchResult); err != nil {
		return nil, fmt.Errorf("failed to parse match analysis: %w", err)
	}

	return &matchResult, nil
}

// GenerateEmbedding creates a text embedding for semantic matching
func (s *AIService) GenerateEmbedding(ctx context.Context, userOpenAIKey, text string) ([]float64, error) {
	provider := s.getProvider(userOpenAIKey)

	if provider.APIKey == "" {
		// Return empty embedding if no API key - will skip semantic matching
		return nil, nil
	}

	// Prepare text for embedding
	embeddingText := text
	if len(text) > 8000 {
		embeddingText = text[:8000] // Truncate for embedding
	}

	var embeddingModel string
	var baseURL string

	if userOpenAIKey != "" {
		// OpenAI embedding
		embeddingModel = "text-embedding-3-small"
		baseURL = "https://api.openai.com/v1"
	} else {
		// Groq doesn't have embeddings, use a simple fallback or skip
		// In production, you might use a free embedding service
		return nil, nil
	}

	requestBody := map[string]interface{}{
		"model": embeddingModel,
		"input": embeddingText,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+provider.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse embedding response: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return result.Data[0].Embedding, nil
}

// CosineSimilarity calculates the cosine similarity between two vectors
func (s *AIService) CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// CalculateSemanticScore converts cosine similarity to a 0-100 score
func (s *AIService) CalculateSemanticScore(resumeEmbedding, jobEmbedding []float64) int {
	if len(resumeEmbedding) == 0 || len(jobEmbedding) == 0 {
		return 50 // Default middle score if embeddings not available
	}

	similarity := s.CosineSimilarity(resumeEmbedding, jobEmbedding)
	// Convert from -1 to 1 range to 0-100
	// Typical resume-job similarities are in 0.3-0.8 range
	score := int((similarity + 1) * 50)
	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}
	return score
}
