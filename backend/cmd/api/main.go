package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-resume-matcher/internal/config"
	"github.com/yourusername/ai-resume-matcher/internal/handlers"
	"github.com/yourusername/ai-resume-matcher/internal/middleware"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
	"github.com/yourusername/ai-resume-matcher/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := repository.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := repository.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis
	redisClient, err := repository.NewRedisClient(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	resumeRepo := repository.NewResumeRepository(db)
	jobRepo := repository.NewJobRepository(db)
	matchRepo := repository.NewMatchRepository(db)

	// Initialize services
	aiService := services.NewAIService(cfg)
	parserService := services.NewParserService()
	authService := services.NewAuthService(cfg, userRepo, redisClient)
	resumeService := services.NewResumeService(resumeRepo, parserService, aiService)
	jobService := services.NewJobService(jobRepo, aiService)
	matchService := services.NewMatchService(matchRepo, aiService, resumeService, jobService)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, cfg)
	resumeHandler := handlers.NewResumeHandler(resumeService)
	jobHandler := handlers.NewJobHandler(jobService)
	matchHandler := handlers.NewMatchHandler(matchService)
	userHandler := handlers.NewUserHandler(userRepo, authService)

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// CORS middleware
	router.Use(middleware.CORS(cfg.AllowedOrigins))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "timestamp": time.Now()})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/google", authHandler.GoogleLogin)
			auth.GET("/google/callback", authHandler.GoogleCallback)
			auth.GET("/github", authHandler.GitHubLogin)
			auth.GET("/github/callback", authHandler.GitHubCallback)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.Auth(authService))
		{
			// User routes
			user := protected.Group("/user")
			{
				user.GET("/profile", userHandler.GetProfile)
				user.PUT("/profile", userHandler.UpdateProfile)
				user.PUT("/api-key", userHandler.UpdateAPIKey)
			}

			// Resume routes
			resumes := protected.Group("/resumes")
			{
				resumes.POST("/upload", resumeHandler.Upload)
				resumes.GET("", resumeHandler.List)
				resumes.GET("/:id", resumeHandler.Get)
				resumes.DELETE("/:id", resumeHandler.Delete)
				resumes.GET("/:id/analysis", resumeHandler.GetAnalysis)
			}

			// Job routes
			jobs := protected.Group("/jobs")
			{
				jobs.POST("", jobHandler.Create)
				jobs.GET("", jobHandler.List)
				jobs.GET("/:id", jobHandler.Get)
				jobs.DELETE("/:id", jobHandler.Delete)
			}

			// Match routes
			matches := protected.Group("/matches")
			{
				matches.POST("", matchHandler.CreateMatch)
				matches.GET("", matchHandler.List)
				matches.GET("/:id", matchHandler.Get)
				matches.DELETE("/:id", matchHandler.Delete)
			}
		}
	}

	// Start server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
