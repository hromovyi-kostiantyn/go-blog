package handlers

import (
	"strconv"
	"strings"

	"go-blog/internal/dto"
	"go-blog/internal/services"
	"go-blog/pkg/response"
	"go-blog/pkg/validator"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService services.UserService
	validator   *validator.CustomValidator
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.NewCustomValidator(),
	}
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get user information
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	user, err := h.userService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	response.Success(c, "User retrieved successfully", user)
}

// GetUserByUsername godoc
// @Summary Get user by username
// @Description Get user information by username
// @Tags users
// @Produce json
// @Param username path string true "User username"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/users/username/{username} [get]
func (h *UserHandler) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		response.BadRequest(c, "Username is required")
		return
	}

	user, err := h.userService.GetByUsername(username)
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	response.Success(c, "User retrieved successfully", user)
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Get list of all users with pagination
// @Tags users
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Users per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.UserResponse}
// @Router /api/v1/users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, err := h.userService.GetAll(page, limit)
	if err != nil {
		response.InternalError(c, "Failed to get users", err.Error())
		return
	}

	response.Paginated(c, "Users retrieved successfully", users.Users, users.Page, users.Limit, users.Total)
}

// GetUserPosts godoc
// @Summary Get user posts
// @Description Get list of user posts
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Posts per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.PostResponse}
// @Router /api/v1/users/{id}/posts [get]
func (h *UserHandler) GetUserPosts(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	posts, err := h.userService.GetUserPosts(uint(userID), page, limit)
	if err != nil {
		response.InternalError(c, "Failed to get user posts", err.Error())
		return
	}

	response.Paginated(c, "User posts retrieved successfully", posts.Posts, posts.Page, posts.Limit, posts.Total)
}

// UpdateProfile godoc
// @Summary Update profile
// @Description Update current user profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "Profile update data"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/v1/auth/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format", err.Error())
		return
	}

	if err := h.validator.Validate(&req); err != nil {
		response.ValidationError(c, "Validation failed", validator.FormatValidationErrors(err))
		return
	}

	user, err := h.userService.UpdateProfile(userID.(uint), &req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.Conflict(c, err.Error())
			return
		}
		response.InternalError(c, "Failed to update profile", err.Error())
		return
	}

	response.Success(c, "Profile updated successfully", user)
}
