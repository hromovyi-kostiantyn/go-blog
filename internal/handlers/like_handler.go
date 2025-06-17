package handlers

import (
	"strconv"
	"strings"

	"go-blog/internal/services"
	"go-blog/pkg/response"

	"github.com/gin-gonic/gin"
)

type LikeHandler struct {
	likeService services.LikeService
}

func NewLikeHandler(likeService services.LikeService) *LikeHandler {
	return &LikeHandler{
		likeService: likeService,
	}
}

// LikePost godoc
// @Summary Like a post
// @Description Like a post
// @Tags likes
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/v1/posts/{id}/like [post]
func (h *LikeHandler) LikePost(c *gin.Context) {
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

	err = h.likeService.LikePost(userID.(uint), uint(postID))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, "Post not found")
			return
		}
		if strings.Contains(err.Error(), "already liked") {
			response.Conflict(c, "Post already liked")
			return
		}
		response.InternalError(c, "Failed to like post", err.Error())
		return
	}

	response.Success(c, "Post liked successfully", nil)
}

// UnlikePost godoc
// @Summary Unlike a post
// @Description Unlike a post
// @Tags likes
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/posts/{id}/like [delete]
func (h *LikeHandler) UnlikePost(c *gin.Context) {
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

	err = h.likeService.UnlikePost(userID.(uint), uint(postID))
	if err != nil {
		if strings.Contains(err.Error(), "not liked") {
			response.BadRequest(c, "Post not liked by user")
			return
		}
		response.InternalError(c, "Failed to unlike post", err.Error())
		return
	}

	response.Success(c, "Post unliked successfully", nil)
}

// GetPostLikes godoc
// @Summary Get post likes
// @Description Get list of users who liked the post
// @Tags likes
// @Produce json
// @Param id path int true "Post ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.UserResponse}
// @Router /api/v1/posts/{id}/likes [get]
func (h *LikeHandler) GetPostLikes(c *gin.Context) {
	idParam := c.Param("id")
	postID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid post ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, err := h.likeService.GetPostLikers(uint(postID), page, limit)
	if err != nil {
		response.InternalError(c, "Failed to get post likes", err.Error())
		return
	}

	response.Paginated(c, "Post likes retrieved successfully", users.Users, users.Page, users.Limit, users.Total)
}

// GetUserLikes godoc
// @Summary Get user likes
// @Description Get list of posts liked by the user
// @Tags likes
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.PaginatedResponse{data=[]dto.PostResponse}
// @Router /api/v1/auth/likes [get]
func (h *LikeHandler) GetUserLikes(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not found in context")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	posts, err := h.likeService.GetUserLikes(userID.(uint), page, limit)
	if err != nil {
		response.InternalError(c, "Failed to get user likes", err.Error())
		return
	}

	response.Paginated(c, "User likes retrieved successfully", posts.Posts, posts.Page, posts.Limit, posts.Total)
}
