package repositories

import (
	"fmt"

	"go-blog/internal/models"

	"gorm.io/gorm"
)

type LikeRepository interface {
	Create(like *models.Like) error
	Delete(userID, postID uint) error
	GetByUserAndPost(userID, postID uint) (*models.Like, error)

	Exists(userID, postID uint) (bool, error)

	GetLikesCountByPost(postID uint) (int64, error)
	GetLikesCountByUser(userID uint) (int64, error)
	GetUserLikes(userID uint, limit, offset int) ([]models.Like, int64, error)
	GetPostLikes(postID uint, limit, offset int) ([]models.Like, int64, error)
}

type likeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) Create(like *models.Like) error {
	if err := r.db.Create(like).Error; err != nil {
		return fmt.Errorf("failed to create like: %w", err)
	}
	return nil
}

func (r *likeRepository) Delete(userID, postID uint) error {
	if err := r.db.Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&models.Like{}).Error; err != nil {
		return fmt.Errorf("failed to delete like: %w", err)
	}
	return nil
}

func (r *likeRepository) GetByUserAndPost(userID, postID uint) (*models.Like, error) {
	var like models.Like
	if err := r.db.Where("user_id = ? AND post_id = ?", userID, postID).
		First(&like).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("like not found")
		}
		return nil, fmt.Errorf("failed to get like: %w", err)
	}
	return &like, nil
}

func (r *likeRepository) Exists(userID, postID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Like{}).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check like existence: %w", err)
	}
	return count > 0, nil
}

func (r *likeRepository) GetLikesCountByPost(postID uint) (int64, error) {
	var count int64
	if err := r.db.Model(&models.Like{}).Where("post_id = ?", postID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count post likes: %w", err)
	}
	return count, nil
}

func (r *likeRepository) GetLikesCountByUser(userID uint) (int64, error) {
	var count int64
	if err := r.db.Model(&models.Like{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count user likes: %w", err)
	}
	return count, nil
}

func (r *likeRepository) GetUserLikes(userID uint, limit, offset int) ([]models.Like, int64, error) {
	var likes []models.Like
	var total int64

	if err := r.db.Model(&models.Like{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count user likes: %w", err)
	}

	query := r.db.Where("user_id = ?", userID).
		Preload("Post").
		Preload("Post.User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC")

	if err := query.Find(&likes).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get user likes: %w", err)
	}

	return likes, total, nil
}

func (r *likeRepository) GetPostLikes(postID uint, limit, offset int) ([]models.Like, int64, error) {
	var likes []models.Like
	var total int64

	if err := r.db.Model(&models.Like{}).Where("post_id = ?", postID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count post likes: %w", err)
	}

	query := r.db.Where("post_id = ?", postID).
		Preload("User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC")

	if err := query.Find(&likes).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get post likes: %w", err)
	}

	return likes, total, nil
}
