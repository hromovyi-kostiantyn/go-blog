package services

import (
	"fmt"
	"time"

	"go-blog/internal/dto"
	"go-blog/internal/models"
	"go-blog/internal/repositories"
)

type PostService interface {
	Create(userID uint, req *dto.CreatePostRequest) (*dto.PostResponse, error)
	GetByID(id uint) (*dto.PostResponse, error)
	Update(userID, postID uint, req *dto.UpdatePostRequest) (*dto.PostResponse, error)
	Delete(userID, postID uint) error
	GetAll(page, limit int) (*dto.PostListResponse, error)
	Search(query string, page, limit int) (*dto.PostListResponse, error)
	GetUserPosts(userID uint, page, limit int) (*dto.PostListResponse, error)
}

type postService struct {
	postRepo repositories.PostRepository
	userRepo repositories.UserRepository
}

func NewPostService(postRepo repositories.PostRepository, userRepo repositories.UserRepository) PostService {
	return &postService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *postService) Create(userID uint, req *dto.CreatePostRequest) (*dto.PostResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	post := &models.Post{
		Title:  req.Title,
		Text:   req.Text,
		Image:  req.Image,
		UserID: userID,
	}

	if err := s.postRepo.Create(post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	createdPost, err := s.postRepo.GetWithUser(post.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created post: %w", err)
	}

	return &dto.PostResponse{
		ID:    createdPost.ID,
		Title: createdPost.Title,
		Text:  createdPost.Text,
		Image: createdPost.Image,
		User: dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		},
		LikesCount: 0,
		CreatedAt:  createdPost.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  createdPost.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *postService) GetByID(id uint) (*dto.PostResponse, error) {
	post, err := s.postRepo.GetWithUser(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return &dto.PostResponse{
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
	}, nil
}

func (s *postService) Update(userID, postID uint, req *dto.UpdatePostRequest) (*dto.PostResponse, error) {
	isOwner, err := s.postRepo.IsOwner(postID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check post ownership: %w", err)
	}
	if !isOwner {
		return nil, fmt.Errorf("access denied: you can only edit your own posts")
	}

	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	if req.Title != nil {
		post.Title = *req.Title
	}
	if req.Text != nil {
		post.Text = *req.Text
	}
	if req.Image != nil {
		post.Image = req.Image
	}

	if err := s.postRepo.Update(post); err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	return s.GetByID(postID)
}

func (s *postService) Delete(userID, postID uint) error {
	isOwner, err := s.postRepo.IsOwner(postID, userID)
	if err != nil {
		return fmt.Errorf("failed to check post ownership: %w", err)
	}
	if !isOwner {
		return fmt.Errorf("access denied: you can only delete your own posts")
	}

	if err := s.postRepo.Delete(postID); err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	return nil
}

func (s *postService) GetAll(page, limit int) (*dto.PostListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	posts, total, err := s.postRepo.GetAll(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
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

func (s *postService) Search(query string, page, limit int) (*dto.PostListResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	posts, total, err := s.postRepo.Search(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search posts: %w", err)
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

func (s *postService) GetUserPosts(userID uint, page, limit int) (*dto.PostListResponse, error) {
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
