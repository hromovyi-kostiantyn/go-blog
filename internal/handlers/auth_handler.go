package handlers

import (
	"strings"

	"go-blog/internal/dto"
	"go-blog/internal/services"
	"go-blog/pkg/response"
	"go-blog/pkg/validator"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
	validator   *validator.CustomValidator
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator.NewCustomValidator(),
	}
}

// Register godoc
// @Summary Registration of user
// @Description Creating new acc
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Credentials"
// @Success 201 {object} response.Response{data=dto.AuthResponse}
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Failure 422 {object} response.Response
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format", err.Error())
		return
	}

	if err := h.validator.Validate(&req); err != nil {
		response.ValidationError(c, "Validation failed", validator.FormatValidationErrors(err))
		return
	}

	authResp, err := h.authService.Register(&req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.Conflict(c, err.Error())
			return
		}
		response.InternalError(c, "Failed to register user", err.Error())
		return
	}

	response.Created(c, "User registered successfully", authResp)
}

// Login godoc
// @Summary Login
// @Description User login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Credentials"
// @Success 200 {object} response.Response{data=dto.AuthResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format", err.Error())
		return
	}

	if err := h.validator.Validate(&req); err != nil {
		response.ValidationError(c, "Validation failed", validator.FormatValidationErrors(err))
		return
	}

	authResp, err := h.authService.Login(&req)
	if err != nil {
		response.Unauthorized(c, "Invalid email or password")
		return
	}

	response.Success(c, "Login successful", authResp)
}

// GetCurrentUser godoc
// @Summary Get current user
// @Description Get current user
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	user, err := h.authService.GetCurrentUser(userID.(uint))
	if err != nil {
		response.InternalError(c, "Failed to get current user", err.Error())
		return
	}

	response.Success(c, "Current user retrieved successfully", user)
}
