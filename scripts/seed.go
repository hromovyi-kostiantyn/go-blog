package main

import (
	"log"

	"go-blog/config"
	"go-blog/internal/database"
	"go-blog/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Printf("Seeding database with test data...")

	users := []models.User{
		{
			Username:  "admin",
			Email:     "admin@example.com",
			FirstName: "admin",
			LastName:  "admin",
		},
		{
			Username:  "john_doe",
			Email:     "john@example.com",
			FirstName: "John",
			LastName:  "Doe",
		},
		{
			Username:  "jane_smith",
			Email:     "jane@example.com",
			FirstName: "Jane",
			LastName:  "Smith",
		},
	}

	for i := range users {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("Failed to hash password:", err)
		}
		users[i].Password = string(hashedPassword)

		result := db.FirstOrCreate(&users[i], models.User{Email: users[i].Email})
		if result.Error != nil {
			log.Printf("Failed to create user %s: %v", users[i].Username, result.Error)
		} else {
			log.Printf("Created/found user: %s", users[i].Username)
		}
	}

	var createdUsers []models.User
	db.Find(&createdUsers)

	if len(createdUsers) == 0 {
		log.Fatal("No users found after creation")
	}

	posts := []models.Post{
		{
			Title:  "Welcome to Go Blog!",
			Text:   "This is the first post in our blog that was created on Go with usage of Gin framework.",
			UserID: createdUsers[0].ID,
		},
		{
			Title:  "Learning Gin Framework",
			Text:   "Gin - is HTTP web-framework, written on Go (Golang). It has API, like fastapi, but way faster.",
			UserID: createdUsers[1].ID,
		},
		{
			Title:  "Docker и Go: ideal combination",
			Text:   "Using Docker with Go makes development much easier",
			UserID: createdUsers[2].ID,
		},
		{
			Title:  "PostgreSQL with Go",
			Text:   "GORM is convenient ORM that makes working with PostgreSQL much easier.",
			UserID: createdUsers[0].ID,
		},
	}

	for i := range posts {
		result := db.FirstOrCreate(&posts[i], models.Post{Title: posts[i].Title})
		if result.Error != nil {
			log.Printf("Failed to create post %s: %v", posts[i].Title, result.Error)
		} else {
			log.Printf("Created/found post: %s", posts[i].Title)
		}
	}

	var createdPosts []models.Post
	db.Find(&createdPosts)

	if len(createdPosts) > 0 && len(createdUsers) > 1 {
		likes := []models.Like{
			{UserID: createdUsers[1].ID, PostID: createdPosts[0].ID},
			{UserID: createdUsers[2].ID, PostID: createdPosts[0].ID},
			{UserID: createdUsers[0].ID, PostID: createdPosts[1].ID},
			{UserID: createdUsers[2].ID, PostID: createdPosts[1].ID},
			{UserID: createdUsers[1].ID, PostID: createdPosts[2].ID},
		}

		for _, like := range likes {
			result := db.FirstOrCreate(&like, models.Like{UserID: like.UserID, PostID: like.PostID})
			if result.Error != nil {
				log.Printf("Failed to create like: %v", result.Error)
			} else {
				log.Printf("Created/found like from user %d to post %d", like.UserID, like.PostID)
			}
		}
	}

	log.Printf("Database seeding completed successfully!")

	var userCount, postCount, likeCount int64
	db.Model(&models.User{}).Count(&userCount)
	db.Model(&models.Post{}).Count(&postCount)
	db.Model(&models.Like{}).Count(&likeCount)

	log.Printf("Database stats: %d users, %d posts, %d likes", userCount, postCount, likeCount)
}
