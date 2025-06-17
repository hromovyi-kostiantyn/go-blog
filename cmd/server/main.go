package main

import (
	"flag"
	"log"
	"net/http"

	"go-blog/config"
	"go-blog/internal/database"
	"go-blog/internal/routes"
	"go-blog/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func main() {
	var (
		runMigrations = flag.Bool("migrate", false, "Run database migrations before starting server")
		skipDBCheck   = flag.Bool("skip-db-check", false, "Skip database tables existence check")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	log.Printf("Starting Go Blog API...")
	log.Printf("Environment: %s", cfg.Environment)
	log.Printf("Port: %s", cfg.Port)

	if *runMigrations {
		log.Printf("Running database migrations...")
		if err := database.RunMigrations(cfg); err != nil {
			log.Fatal("Failed to run migrations:", err)
		}
		log.Printf("Database migrations completed successfully")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Printf("Connected to database successfully")

	if !*skipDBCheck {
		if err := database.CheckTablesExist(db); err != nil {
			log.Fatal("Database tables check failed:", err, "\nRun migrations with: make migrate-up")
		}
	}

	jwtUtil := jwt.NewJWTUtil(cfg.JWT.Secret)

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	routes.SetupMiddleware(router)

	routes.SetupRoutes(router, db, jwtUtil)

	router.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		var dbStatus string = "ok"
		if err != nil || sqlDB.Ping() != nil {
			dbStatus = "error"
		}

		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"message":     "Go Blog API is running",
			"environment": cfg.Environment,
			"database":    dbStatus,
			"version":     "1.0.0",
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":        "Go Blog API",
			"version":     "1.0.0",
			"description": "RESTful API for Go Blog application",
			"endpoints": map[string]string{
				"health":   "/health",
				"api_docs": "/api/v1",
				"swagger":  "/docs (if enabled)",
				"auth":     "/api/v1/auth",
				"posts":    "/api/v1/posts",
				"users":    "/api/v1/users",
			},
		})
	})

	router.GET("/api/v1", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"api_version": "v1",
			"endpoints": map[string]interface{}{
				"auth": map[string]string{
					"register": "POST /api/v1/auth/register",
					"login":    "POST /api/v1/auth/login",
					"me":       "GET /api/v1/auth/me (auth required)",
					"profile":  "PUT /api/v1/auth/profile (auth required)",
					"likes":    "GET /api/v1/auth/likes (auth required)",
				},
				"posts": map[string]string{
					"list":   "GET /api/v1/posts",
					"get":    "GET /api/v1/posts/:id",
					"search": "GET /api/v1/posts/search?q=query",
					"create": "POST /api/v1/posts (auth required)",
					"update": "PUT /api/v1/posts/:id (auth required)",
					"delete": "DELETE /api/v1/posts/:id (auth required)",
				},
				"likes": map[string]string{
					"like":       "POST /api/v1/posts/:id/like (auth required)",
					"unlike":     "DELETE /api/v1/posts/:id/like (auth required)",
					"post_likes": "GET /api/v1/posts/:id/likes",
				},
				"users": map[string]string{
					"list":        "GET /api/v1/users",
					"get":         "GET /api/v1/users/:id",
					"by_username": "GET /api/v1/users/username/:username",
					"posts":       "GET /api/v1/users/:id/posts",
				},
			},
		})
	})

	log.Printf("Server starting on port %s", cfg.Port)
	log.Printf("Health check: http://localhost:%s/health", cfg.Port)
	log.Printf("API docs: http://localhost:%s/api/v1", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
