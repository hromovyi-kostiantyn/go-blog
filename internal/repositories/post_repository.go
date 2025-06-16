package repositories

import (
	"fmt"

	"go-blog/internal/models"

	"gorm.io/gorm"
)

type PostRepository interface {
	Create(post *models.Post) error
	GetByID(id uint) (*models.Post, error)
	Update(post *models.Post) error
	Delete(id uint) error

	GetAll(limit, offset int) ([]models.Post, int64, error)
	GetByUserID(userID uint, limit, offset int) ([]models.Post, int64, error)
	GetWithUser(id uint) (*models.Post, error)
	GetWithLikes(id uint) (*models.Post, error)
	GetWithLikesCount(id uint) (*models.Post, error)

	Search(query string, limit, offset int) ([]models.Post, int64, error)

	IsOwner(postID, userID uint) (bool, error)
}

type postRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(post *models.Post) error {
	if err := r.db.Create(post).Error; err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}
	return nil
}

func (r *postRepository) GetByID(id uint) (*models.Post, error) {
	var post models.Post
	if err := r.db.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("post with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get post by id: %w", err)
	}
	return &post, nil
}

func (r *postRepository) Update(post *models.Post) error {
	if err := r.db.Save(post).Error; err != nil {
		return fmt.Errorf("failed to update post: %w", err)
	}
	return nil
}

func (r *postRepository) Delete(id uint) error {
	if err := r.db.Delete(&models.Post{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	return nil
}

func (r *postRepository) GetAll(limit, offset int) ([]models.Post, int64, error) {
	var posts []models.Post
	var total int64

	if err := r.db.Model(&models.Post{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count posts: %w", err)
	}

	query := r.db.Preload("User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC")

	if err := query.Find(&posts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get posts: %w", err)
	}

	for i := range posts {
		var likesCount int64
		r.db.Model(&models.Like{}).Where("post_id = ?", posts[i].ID).Count(&likesCount)
		posts[i].LikesCount = likesCount
	}

	return posts, total, nil
}

func (r *postRepository) GetByUserID(userID uint, limit, offset int) ([]models.Post, int64, error) {
	var posts []models.Post
	var total int64

	if err := r.db.Model(&models.Post{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count user posts: %w", err)
	}

	query := r.db.Where("user_id = ?", userID).
		Preload("User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC")

	if err := query.Find(&posts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get user posts: %w", err)
	}

	for i := range posts {
		var likesCount int64
		r.db.Model(&models.Like{}).Where("post_id = ?", posts[i].ID).Count(&likesCount)
		posts[i].LikesCount = likesCount
	}

	return posts, total, nil
}

func (r *postRepository) GetWithUser(id uint) (*models.Post, error) {
	var post models.Post
	if err := r.db.Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("post with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get post with user: %w", err)
	}

	var likesCount int64
	r.db.Model(&models.Like{}).Where("post_id = ?", post.ID).Count(&likesCount)
	post.LikesCount = likesCount

	return &post, nil
}

func (r *postRepository) GetWithLikes(id uint) (*models.Post, error) {
	var post models.Post
	if err := r.db.Preload("Likes").Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("post with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get post with likes: %w", err)
	}

	post.LikesCount = int64(len(post.Likes))
	return &post, nil
}

func (r *postRepository) GetWithLikesCount(id uint) (*models.Post, error) {
	var post models.Post
	if err := r.db.Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("post with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	var likesCount int64
	if err := r.db.Model(&models.Like{}).Where("post_id = ?", post.ID).Count(&likesCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count likes: %w", err)
	}
	post.LikesCount = likesCount

	return &post, nil
}

func (r *postRepository) Search(query string, limit, offset int) ([]models.Post, int64, error) {
	var posts []models.Post
	var total int64

	searchQuery := "%" + query + "%"

	if err := r.db.Model(&models.Post{}).
		Where("title ILIKE ? OR text ILIKE ?", searchQuery, searchQuery).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count search results: %w", err)
	}

	dbQuery := r.db.Where("title ILIKE ? OR text ILIKE ?", searchQuery, searchQuery).
		Preload("User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC")

	if err := dbQuery.Find(&posts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search posts: %w", err)
	}

	for i := range posts {
		var likesCount int64
		r.db.Model(&models.Like{}).Where("post_id = ?", posts[i].ID).Count(&likesCount)
		posts[i].LikesCount = likesCount
	}

	return posts, total, nil
}

func (r *postRepository) IsOwner(postID, userID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Post{}).
		Where("id = ? AND user_id = ?", postID, userID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check post ownership: %w", err)
	}
	return count > 0, nil
}
