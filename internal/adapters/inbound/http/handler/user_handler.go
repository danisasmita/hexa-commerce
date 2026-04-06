package handler

import (
	"backend/internal/adapters/inbound/http/dto/request"
	"backend/internal/adapters/inbound/http/dto/response"
	"backend/internal/core/domain"
	"backend/internal/core/ports/inbound"
	"net/http"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	userService inbound.UserService
}

func NewUserHandler(userService inbound.UserService) *userHandler {
	return &userHandler{
		userService: userService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user with email, password, and name
// @Tags users
// @Accept  json
// @Produce  json
// @Param user body request.RegisterRequest true "User Registration Info"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /users/register [post]
func (h *userHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &domain.User{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
	}

	if err := h.userService.Register(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}

// Login godoc
// @Summary User Login
// @Description Authenticate user and return JWT token
// @Tags users
// @Accept  json
// @Produce  json
// @Param login body request.LoginRequest true "Login Credentials"
// @Success 200 {object} response.LoginResponse
// @Failure 401 {object} map[string]string
// @Router /users/login [post]
func (h *userHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.userService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response.LoginResponse{Token: token})
}
