package dto

type CreatePostRequest struct {
	Title string  `json:"title" binding:"required,min=1,max=255"`
	Text  string  `json:"text" binding:"required,min=1"`
	Image *string `json:"image,omitempty" binding:"omitempty,url,max=500"`
}

type UpdatePostRequest struct {
	Title *string `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	Text  *string `json:"text,omitempty" binding:"omitempty,min=1"`
	Image *string `json:"image,omitempty" binding:"omitempty,url,max=500"`
}

type PostResponse struct {
	ID         uint         `json:"id"`
	Title      string       `json:"title"`
	Text       string       `json:"text"`
	Image      *string      `json:"image,omitempty"`
	User       UserResponse `json:"user"`
	LikesCount int64        `json:"likes_count"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

type PostListResponse struct {
	Posts []PostResponse `json:"posts"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}
