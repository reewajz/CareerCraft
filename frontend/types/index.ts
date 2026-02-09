export interface User {
  id: string;
  email: string;
  name: string;
  avatar_url: string;
  provider: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
  expires_at: string;
}

export interface Skill {
  name: string;
  category: string;
  proficiency: string;
}

export interface Experience {
  company: string;
  title: string;
  location: string;
  start_date: string;
  end_date: string;
  description: string;
  highlights: string[];
}

export interface Education {
  institution: string;
  degree: string;
  field: string;
  start_date: string;
  end_date: string;
  gpa?: string;
}

export interface ResumeData {
  name: string;
  email: string;
  phone: string;
  location: string;
  summary: string;
  skills: Skill[];
  experience: Experience[];
  education: Education[];
  certifications: string[];
  total_years_experience: number;
}

export interface Resume {
  id: string;
  user_id: string;
  file_name: string;
  file_type: string;
  raw_text: string;
  parsed_data: ResumeData | null;
  created_at: string;
  updated_at: string;
}

export interface JobSkill {
  name: string;
  category: string;
  importance: string;
}

export interface Requirement {
  description: string;
  type: string;
  required: boolean;
}

export interface JobData {
  title: string;
  company: string;
  location: string;
  job_type: string;
  remote: string;
  summary: string;
  required_skills: JobSkill[];
  preferred_skills: JobSkill[];
  requirements: Requirement[];
  responsibilities: string[];
  benefits: string[];
  salary_range?: string;
  min_years_experience: number;
}

export interface JobDescription {
  id: string;
  user_id: string;
  title: string;
  company: string;
  location: string;
  raw_text: string;
  parsed_data: JobData | null;
  created_at: string;
  updated_at: string;
}

export interface ScoreBreakdown {
  skill_match: number;
  experience_match: number;
  education_match: number;
  semantic_match: number;
}

export interface MatchedSkill {
  skill: string;
  resume_evidence: string;
  job_requirement: string;
  match_strength: string;
}

export interface MissingSkill {
  skill: string;
  importance: string;
  suggestion: string;
}

export interface ExperienceGap {
  requirement: string;
  current_state: string;
  gap_severity: string;
  suggestion: string;
}

export interface Improvement {
  area: string;
  current_issue: string;
  suggestion: string;
  impact: string;
  example?: string;
}

export interface MatchResult {
  overall_score: number;
  score_breakdown: ScoreBreakdown;
  matching_skills: MatchedSkill[];
  missing_skills: MissingSkill[];
  experience_gaps: ExperienceGap[];
  strengths: string[];
  improvements: Improvement[];
  summary: string;
  recommendation: string;
}

export interface Match {
  id: string;
  user_id: string;
  resume_id: string;
  job_id: string;
  score: number;
  analysis: MatchResult;
  created_at: string;
}
