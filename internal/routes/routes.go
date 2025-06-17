package routes

import (
	"go-blog/internal/handlers"
	"go-blog/internal/middleware"
	"go-blog/internal/repositories"
	"go-blog/internal/services"
	"go-blog/pkg/jwt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupMiddleware(router *gin.Engine) {
	router.Use(middleware.CustomLogger())
	router.Use(middleware.CustomRecovery())
	router.Use(middleware.CORS())

	if gin.Mode() == gin.DebugMode {
		router.Use(middleware.RequestLogger())
	}
}

func SetupRoutes(router *gin.Engine, db *gorm.DB, jwtUtil jwt.JWTUtil) {

	userRepo := repositories.NewUserRepository(db)
	postRepo := repositories.NewPostRepository(db)
	likeRepo := repositories.NewLikeRepository(db)

	authService := services.NewAuthService(userRepo, jwtUtil)
	userService := services.NewUserService(userRepo, postRepo)
	postService := services.NewPostService(postRepo, userRepo)
	likeService := services.NewLikeService(likeRepo, postRepo, userRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	postHandler := handlers.NewPostHandler(postService)
	likeHandler := handlers.NewLikeHandler(likeService)

	api := router.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	posts := api.Group("/posts")
	{
		posts.GET("", postHandler.GetAllPosts)
		posts.GET("/search", postHandler.SearchPosts)
		posts.GET("/:id", postHandler.GetPost)
		posts.GET("/:id/likes", likeHandler.GetPostLikes)
	}

	users := api.Group("/users")
	{
		users.GET("", userHandler.GetAllUsers)
		users.GET("/:id", userHandler.GetUser)
		users.GET("/username/:username", userHandler.GetUserByUsername)
		users.GET("/:id/posts", userHandler.GetUserPosts)
	}

	protected := api.Group("")
	protected.Use(middleware.JWTAuth(jwtUtil))
	{
		authProtected := protected.Group("/auth")
		{
			authProtected.GET("/me", authHandler.GetCurrentUser)
			authProtected.PUT("/profile", userHandler.UpdateProfile)
			authProtected.GET("/likes", likeHandler.GetUserLikes)
		}

		postsProtected := protected.Group("/posts")
		{
			postsProtected.POST("", postHandler.CreatePost)
			postsProtected.PUT("/:id", postHandler.UpdatePost)
			postsProtected.DELETE("/:id", postHandler.DeletePost)
			postsProtected.POST("/:id/like", likeHandler.LikePost)
			postsProtected.DELETE("/:id/like", likeHandler.UnlikePost)
		}
	}
}
