package api

import (
	"net/http"
	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/middleware"
	"xhl_cpa_mini/internal/model"
	"xhl_cpa_mini/internal/repository"
	"xhl_cpa_mini/pkg/response"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// RegisterRequest represents the registration payload
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest represents the login payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body      RegisterRequest true "Register Info"
// @Success      201     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Router       /api/v1/auth/register [post]
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	repo := repository.NewUserRepository(repository.NewRepository(config.GetDB()))

	// Check if user exists
	existingUser, err := repo.FindByUsername(c.Request.Context(), req.Username)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if existingUser != nil {
		response.Error(c, http.StatusBadRequest, "Username already exists")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
	}

	if err := repo.Create(c.Request.Context(), user); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	response.Success(c, gin.H{"message": "User registered successfully"})
}

// Login godoc
// @Summary      Login
// @Description  Login with username and password to get JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body      LoginRequest true "Login Info"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Failure      401     {object}  map[string]string
// @Router       /api/v1/auth/login [post]
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	repo := repository.NewUserRepository(repository.NewRepository(config.GetDB()))

	user, err := repo.FindByUsername(c.Request.Context(), req.Username)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if user == nil {
		response.Error(c, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		response.Error(c, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	// Generate Token
	token, err := middleware.GenerateToken(user.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	response.Success(c, gin.H{"token": token})
}
