# AI Resume Matcher

A production-ready AI-powered Resume ↔ Job Matcher platform that helps job seekers understand why they match or don't match a job description and provides actionable, AI-driven improvements.

## Features

- **Resume Upload & Analysis**: Upload PDF/DOCX resumes and get AI-powered skill extraction
- **Job Description Parsing**: Paste any job description for automatic requirement analysis
- **Smart Matching**: AI compares your resume against job requirements with detailed scoring
- **Gap Analysis**: Identify missing skills and experience gaps with actionable suggestions
- **Resume Improvements**: Get specific recommendations to improve your resume for each job

## Tech Stack

### Backend
- **Go (Golang)** with Gin HTTP framework
- **PostgreSQL** for data storage
- **Redis** for caching and session management
- JWT authentication with OAuth (Google/GitHub)

### Frontend
- **Next.js 14** (App Router)
- **React 18** with TypeScript
- **Tailwind CSS** + shadcn/ui components
- Zustand for state management

### AI
- **Groq** (free tier) or **OpenAI** for LLM
- Semantic matching with embeddings
- Multi-step analysis pipeline

## Project Structure

```
├── backend/
│   ├── cmd/api/main.go          # Entry point
│   ├── internal/
│   │   ├── config/              # Configuration
│   │   ├── handlers/            # HTTP handlers
│   │   ├── middleware/          # Auth, CORS middleware
│   │   ├── models/              # Data models
│   │   ├── repository/          # Database operations
│   │   └── services/            # Business logic + AI
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── app/                     # Next.js App Router pages
│   ├── components/              # React components
│   ├── lib/                     # Utilities, API client, store
│   ├── types/                   # TypeScript types
│   ├── Dockerfile
│   └── package.json
├── docker-compose.yml           # Full stack deployment
└── docker-compose.dev.yml       # Development (DB + Redis only)
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.22+ (for local backend development)
- Node.js 20+ (for local frontend development)
- (Optional) Groq API key or OpenAI API key

### 1. Clone and Setup

```bash
cd findme

# Copy environment files
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

### 2. Configure Environment

Edit `backend/.env`:

```env
# Required: Get a free API key from https://console.groq.com
GROQ_API_KEY=your-groq-api-key

# Optional: OAuth providers
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GITHUB_CLIENT_ID=your-github-client-id
GITHUB_CLIENT_SECRET=your-github-client-secret

# Change in production!
JWT_SECRET=your-super-secret-key-min-32-characters
```

### 3. Run with Docker

**Option A: Full Stack (Recommended for testing)**
```bash
docker-compose up -d
```
- Frontend: http://localhost:3000
- Backend: http://localhost:8080

**Option B: Development Mode (Hot Reload)**
```bash
# Start database and redis
docker-compose -f docker-compose.dev.yml up -d

# In terminal 1 - Backend
cd backend
cp .env.example .env  # Edit with your config
go mod tidy
go run cmd/api/main.go

# In terminal 2 - Frontend
cd frontend
npm install
npm run dev
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register with email/password
- `POST /api/v1/auth/login` - Login
- `GET /api/v1/auth/google` - Google OAuth
- `GET /api/v1/auth/github` - GitHub OAuth
- `POST /api/v1/auth/refresh` - Refresh token

### User
- `GET /api/v1/user/profile` - Get profile
- `PUT /api/v1/user/profile` - Update profile
- `PUT /api/v1/user/api-key` - Set OpenAI API key

### Resumes
- `POST /api/v1/resumes/upload` - Upload resume (multipart/form-data)
- `GET /api/v1/resumes` - List resumes
- `GET /api/v1/resumes/:id` - Get resume
- `DELETE /api/v1/resumes/:id` - Delete resume

### Jobs
- `POST /api/v1/jobs` - Create job description
- `GET /api/v1/jobs` - List jobs
- `GET /api/v1/jobs/:id` - Get job
- `DELETE /api/v1/jobs/:id` - Delete job

### Matches
- `POST /api/v1/matches` - Create match analysis
- `GET /api/v1/matches` - List matches
- `GET /api/v1/matches/:id` - Get match details
- `DELETE /api/v1/matches/:id` - Delete match

## AI Prompts

The system uses structured prompts for each analysis step. See `backend/internal/services/ai_service.go` for the exact prompts:

1. **Resume Analysis** - Extracts skills, experience, education
2. **Job Analysis** - Parses requirements, skills, responsibilities
3. **Match Analysis** - Compares resume vs job with scoring

All prompts enforce JSON-only responses for reliable parsing.

## Deployment

### Frontend (Vercel)

1. Push code to GitHub
2. Import project to Vercel
3. Set environment variable:
   ```
   NEXT_PUBLIC_API_URL=https://your-backend-url.com
   ```
4. Deploy

### Backend (Railway/Render/Fly.io)

1. Create PostgreSQL and Redis instances
2. Set environment variables from `.env.example`
3. Deploy the backend directory

### Backend (Docker on VPS)

```bash
# Build and run
docker build -t resume-matcher-api ./backend
docker run -d \
  -p 8080:8080 \
  -e DATABASE_URL=your-db-url \
  -e REDIS_URL=your-redis-url \
  -e JWT_SECRET=your-secret \
  -e GROQ_API_KEY=your-key \
  resume-matcher-api
```

## Configuration Options

| Variable | Description | Default |
|----------|-------------|---------|
| `GROQ_API_KEY` | Groq API key for free LLM | - |
| `OPENAI_MODEL` | OpenAI model when user provides key | gpt-4-turbo-preview |
| `GROQ_MODEL` | Groq model for free tier | llama-3.1-70b-versatile |
| `JWT_SECRET` | Secret for JWT signing | Must set in production |
| `JWT_EXPIRY` | Access token expiry | 24h |
| `FRONTEND_URL` | Frontend URL for CORS/OAuth | http://localhost:3000 |

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT License - See LICENSE file for details.
# CareerCraft
