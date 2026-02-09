package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-resume-matcher/internal/config"
	"github.com/yourusername/ai-resume-matcher/internal/repository"
	"github.com/yourusername/ai-resume-matcher/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
	cfg         *config.Config
}

func NewAuthHandler(authService *services.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
	}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required,min=2"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type AuthResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    string       `json:"expires_at"`
}

type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Provider  string `json:"provider"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, tokens, err := h.authService.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if err == repository.ErrUserAlreadyExists {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user"})
		return
	}

	c.JSON(http.StatusCreated, AuthResponse{
		User: UserResponse{
			ID:        user.ID.String(),
			Email:     user.Email,
			Name:      user.Name,
			AvatarURL: user.AvatarURL,
			Provider:  user.Provider,
		},
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, tokens, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to login"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		User: UserResponse{
			ID:        user.ID.String(),
			Email:     user.Email,
			Name:      user.Name,
			AvatarURL: user.AvatarURL,
			Provider:  user.Provider,
		},
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.authService.RefreshTokens(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_at":    tokens.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token, exists := c.Get("token")
	if !exists {
		c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
		return
	}

	_ = h.authService.Logout(c.Request.Context(), token.(string))
	c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
}

// Google OAuth
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.cfg.GoogleClientID == "" {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Google OAuth not configured"})
		return
	}

	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=email%%20profile&access_type=offline",
		h.cfg.GoogleClientID,
		url.QueryEscape(h.cfg.GoogleRedirectURL),
	)
	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=No+code+provided")
		return
	}

	// Exchange code for token
	tokenResp, err := http.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"code":          {code},
		"client_id":     {h.cfg.GoogleClientID},
		"client_secret": {h.cfg.GoogleClientSecret},
		"redirect_uri":  {h.cfg.GoogleRedirectURL},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+exchange+code")
		return
	}
	defer tokenResp.Body.Close()

	var tokenData struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenData); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+parse+token")
		return
	}

	// Get user info
	userResp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + tokenData.AccessToken)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+get+user+info")
		return
	}
	defer userResp.Body.Close()

	var userData struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(userResp.Body).Decode(&userData); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+parse+user+info")
		return
	}

	// Login or create user
	user, tokens, err := h.authService.LoginOrCreateOAuth(
		c.Request.Context(),
		"google",
		userData.ID,
		userData.Email,
		userData.Name,
		userData.Picture,
	)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+authenticate")
		return
	}

	// Redirect to frontend with tokens
	redirectURL := fmt.Sprintf(
		"%s/auth/callback?access_token=%s&refresh_token=%s&user_id=%s",
		h.cfg.FrontendURL,
		tokens.AccessToken,
		tokens.RefreshToken,
		user.ID.String(),
	)
	c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}

// GitHub OAuth
func (h *AuthHandler) GitHubLogin(c *gin.Context) {
	if h.cfg.GitHubClientID == "" {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "GitHub OAuth not configured"})
		return
	}

	authURL := fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=user:email",
		h.cfg.GitHubClientID,
		url.QueryEscape(h.cfg.GitHubRedirectURL),
	)
	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

func (h *AuthHandler) GitHubCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=No+code+provided")
		return
	}

	// Exchange code for token
	req, _ := http.NewRequest("POST", "https://github.com/login/oauth/access_token", nil)
	q := req.URL.Query()
	q.Add("client_id", h.cfg.GitHubClientID)
	q.Add("client_secret", h.cfg.GitHubClientSecret)
	q.Add("code", code)
	q.Add("redirect_uri", h.cfg.GitHubRedirectURL)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	tokenResp, err := client.Do(req)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+exchange+code")
		return
	}
	defer tokenResp.Body.Close()

	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenData); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+parse+token")
		return
	}

	// Get user info
	userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
	userResp, err := client.Do(userReq)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+get+user+info")
		return
	}
	defer userResp.Body.Close()

	var userData struct {
		ID        int    `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(userResp.Body).Decode(&userData); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+parse+user+info")
		return
	}

	// If email is private, fetch from emails endpoint
	if userData.Email == "" {
		emailReq, _ := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
		emailReq.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
		emailResp, err := client.Do(emailReq)
		if err == nil {
			defer emailResp.Body.Close()
			var emails []struct {
				Email    string `json:"email"`
				Primary  bool   `json:"primary"`
				Verified bool   `json:"verified"`
			}
			if json.NewDecoder(emailResp.Body).Decode(&emails) == nil {
				for _, e := range emails {
					if e.Primary && e.Verified {
						userData.Email = e.Email
						break
					}
				}
			}
		}
	}

	name := userData.Name
	if name == "" {
		name = userData.Login
	}

	// Login or create user
	user, tokens, err := h.authService.LoginOrCreateOAuth(
		c.Request.Context(),
		"github",
		fmt.Sprintf("%d", userData.ID),
		userData.Email,
		name,
		userData.AvatarURL,
	)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL+"/auth/error?message=Failed+to+authenticate")
		return
	}

	// Redirect to frontend with tokens
	redirectURL := fmt.Sprintf(
		"%s/auth/callback?access_token=%s&refresh_token=%s&user_id=%s",
		h.cfg.FrontendURL,
		tokens.AccessToken,
		tokens.RefreshToken,
		user.ID.String(),
	)
	c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}
