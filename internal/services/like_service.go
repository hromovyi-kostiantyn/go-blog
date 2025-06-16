package services

import (
	"fmt"
	"time"

	"go-blog/internal/dto"
	"go-blog/internal/models"
	"go-blog/internal/repositories"
)

type LikeService interface {
	LikePost(userID, postID uint) error
	UnlikePost(userID, postID uint) error
	IsPostLikedByUser(userID, postID uint) (bool, error)
	GetPostLikesCount(postID uint) (int64, error)
	GetUserLikes(userID uint, page, limit int) (*dto.PostListResponse, error)
	GetPostLikers(postID uint, page, limit int) (*dto.UserListResponse, error)
}

type likeService struct {
	likeRepo repositories.LikeRepository
	postRepo repositories.PostRepository
	userRepo repositories.UserRepository
}

func NewLikeService(likeRepo repositories.LikeRepository, postRepo repositories.PostRepository, userRepo repositories.UserRepository) LikeService {
	return &likeService{
		likeRepo: likeRepo,
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *likeService) LikePost(userID, postID uint) error {
	_, err := s.postRepo.GetByID(postID)
	if err != nil {
		return fmt.Errorf("post not found: %w", err)
	}

	exists, err := s.likeRepo.Exists(userID, postID)
	if err != nil {
		return fmt.Errorf("failed to check like existence: %w", err)
	}
	if exists {
		return fmt.Errorf("post already liked by user")
	}

	like := &models.Like{
		UserID: userID,
		PostID: postID,
	}

	if err := s.likeRepo.Create(like); err != nil {
		return fmt.Errorf("failed to create like: %w", err)
	}

	return nil
}

func (s *likeService) UnlikePost(userID, postID uint) error {
	exists, err := s.likeRepo.Exists(userID, postID)
	if err != nil {
		return fmt.Errorf("failed to check like existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("post not liked by user")
	}

	if err := s.likeRepo.Delete(userID, postID); err != nil {
		return fmt.Errorf("failed to delete like: %w", err)
	}

	return nil
}

func (s *likeService) IsPostLikedByUser(userID, postID uint) (bool, error) {
	return s.likeRepo.Exists(userID, postID)
}

func (s *likeService) GetPostLikesCount(postID uint) (int64, error) {
	return s.likeRepo.GetLikesCountByPost(postID)
}

func (s *likeService) GetUserLikes(userID uint, page, limit int) (*dto.PostListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	likes, total, err := s.likeRepo.GetUserLikes(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user likes: %w", err)
	}

	var postResponses []dto.PostResponse
	for _, like := range likes {
		postResponses = append(postResponses, dto.PostResponse{
			ID:    like.Post.ID,
			Title: like.Post.Title,
			Text:  like.Post.Text,
			Image: like.Post.Image,
			User: dto.UserResponse{
				ID:        like.Post.User.ID,
				Username:  like.Post.User.Username,
				Email:     like.Post.User.Email,
				FirstName: like.Post.User.FirstName,
				LastName:  like.Post.User.LastName,
			},
			LikesCount: 0, // Можно добавить подсчет, если нужно
			CreatedAt:  like.Post.CreatedAt.Format(time.RFC3339),
			UpdatedAt:  like.Post.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &dto.PostListResponse{
		Posts: postResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *likeService) GetPostLikers(postID uint, page, limit int) (*dto.UserListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	likes, total, err := s.likeRepo.GetPostLikes(postID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get post likes: %w", err)
	}

	var userResponses []dto.UserResponse
	for _, like := range likes {
		userResponses = append(userResponses, dto.UserResponse{
			ID:        like.User.ID,
			Username:  like.User.Username,
			Email:     like.User.Email,
			FirstName: like.User.FirstName,
			LastName:  like.User.LastName,
		})
	}

	return &dto.UserListResponse{
		Users: userResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}
