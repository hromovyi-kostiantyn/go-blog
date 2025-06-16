package services

import (
	"fmt"
	"time"

	"go-blog/internal/dto"
	"go-blog/internal/repositories"
)

type UserService interface {
	GetByID(id uint) (*dto.UserResponse, error)
	GetByUsername(username string) (*dto.UserResponse, error)
	GetAll(page, limit int) (*dto.UserListResponse, error)
	GetUserPosts(userID uint, page, limit int) (*dto.PostListResponse, error)
	UpdateProfile(userID uint, req *dto.UpdateProfileRequest) (*dto.UserResponse, error)
	DeleteAccount(userID uint) error
}

type userService struct {
	userRepo repositories.UserRepository
	postRepo repositories.PostRepository
}

func NewUserService(userRepo repositories.UserRepository, postRepo repositories.PostRepository) UserService {
	return &userService{
		userRepo: userRepo,
		postRepo: postRepo,
	}
}

func (s *userService) GetByID(id uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}, nil
}

func (s *userService) GetByUsername(username string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}, nil
}

func (s *userService) GetAll(page, limit int) (*dto.UserListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	users, total, err := s.userRepo.GetAll(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	var userResponses []dto.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		})
	}

	return &dto.UserListResponse{
		Users: userResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *userService) GetUserPosts(userID uint, page, limit int) (*dto.PostListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	posts, total, err := s.postRepo.GetByUserID(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user posts: %w", err)
	}

	var postResponses []dto.PostResponse
	for _, post := range posts {
		postResponses = append(postResponses, dto.PostResponse{
			ID:    post.ID,
			Title: post.Title,
			Text:  post.Text,
			Image: post.Image,
			User: dto.UserResponse{
				ID:        post.User.ID,
				Username:  post.User.Username,
				Email:     post.User.Email,
				FirstName: post.User.FirstName,
				LastName:  post.User.LastName,
			},
			LikesCount: post.LikesCount,
			CreatedAt:  post.CreatedAt.Format(time.RFC3339),
			UpdatedAt:  post.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &dto.PostListResponse{
		Posts: postResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *userService) UpdateProfile(userID uint, req *dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Username != nil {
		exists, err := s.userRepo.ExistsByUsername(*req.Username)
		if err != nil {
			return nil, fmt.Errorf("failed to check username existence: %w", err)
		}
		if exists {
			existingUser, err := s.userRepo.GetByUsername(*req.Username)
			if err == nil && existingUser.ID != userID {
				return nil, fmt.Errorf("username %s already exists", *req.Username)
			}
		}
		user.Username = *req.Username
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}, nil
}

func (s *userService) DeleteAccount(userID uint) error {
	if err := s.userRepo.Delete(userID); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}
