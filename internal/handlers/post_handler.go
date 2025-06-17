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

type PostHandler struct {
	postService services.PostService
	validator   *validator.CustomValidator
}

func NewPostHandler(postService services.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
		validator:   validator.NewCustomValidator(),
	}
}

// GetAllPosts godoc
// @Summary Get all posts
// @Description Get list of all posts with pagination
// @Tags posts
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Posts per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.PostResponse}
// @Router /api/v1/posts [get]
func (h *PostHandler) GetAllPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	posts, err := h.postService.GetAll(page, limit)
	if err != nil {
		response.InternalError(c, "Failed to get posts", err.Error())
		return
	}

	response.Paginated(c, "Posts retrieved successfully", posts.Posts, posts.Page, posts.Limit, posts.Total)
}

// GetPost godoc
// @Summary Get post by ID
// @Description Get detailed post information
// @Tags posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} response.Response{data=dto.PostResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/posts/{id} [get]
func (h *PostHandler) GetPost(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid post ID")
		return
	}

	post, err := h.postService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "Post not found")
		return
	}

	response.Success(c, "Post retrieved successfully", post)
}

// CreatePost godoc
// @Summary Create new post
// @Description Create a new post (requires authentication)
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePostRequest true "Post creation data"
// @Success 201 {object} response.Response{data=dto.PostResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 422 {object} response.Response
// @Router /api/v1/posts [post]
func (h *PostHandler) CreatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	var req dto.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format", err.Error())
		return
	}

	if err := h.validator.Validate(&req); err != nil {
		response.ValidationError(c, "Validation failed", validator.FormatValidationErrors(err))
		return
	}

	post, err := h.postService.Create(userID.(uint), &req)
	if err != nil {
		response.InternalError(c, "Failed to create post", err.Error())
		return
	}

	response.Created(c, "Post created successfully", post)
}

// UpdatePost godoc
// @Summary Update post
// @Description Update existing post (author only)
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Param request body dto.UpdatePostRequest true "Post update data"
// @Success 200 {object} response.Response{data=dto.PostResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/posts/{id} [put]
func (h *PostHandler) UpdatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	idParam := c.Param("id")
	postID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid post ID")
		return
	}

	var req dto.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format", err.Error())
		return
	}

	if err := h.validator.Validate(&req); err != nil {
		response.ValidationError(c, "Validation failed", validator.FormatValidationErrors(err))
		return
	}

	post, err := h.postService.Update(userID.(uint), uint(postID), &req)
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			response.Forbidden(c, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, "Post not found")
			return
		}
		response.InternalError(c, "Failed to update post", err.Error())
		return
	}

	response.Success(c, "Post updated successfully", post)
}

// DeletePost godoc
// @Summary Delete post
// @Description Delete post (author only)
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/posts/{id} [delete]
func (h *PostHandler) DeletePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	idParam := c.Param("id")
	postID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid post ID")
		return
	}

	err = h.postService.Delete(userID.(uint), uint(postID))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			response.Forbidden(c, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, "Post not found")
			return
		}
		response.InternalError(c, "Failed to delete post", err.Error())
		return
	}

	response.Success(c, "Post deleted successfully", nil)
}

// SearchPosts godoc
// @Summary Search posts
// @Description Search posts by title and content
// @Tags posts
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Posts per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.PostResponse}
// @Router /api/v1/posts/search [get]
func (h *PostHandler) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		response.BadRequest(c, "Search query is required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	posts, err := h.postService.Search(query, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to search posts", err.Error())
		return
	}

	response.Paginated(c, "Posts found successfully", posts.Posts, posts.Page, posts.Limit, posts.Total)
}
