package main

import (
	"flag"
	"log"
	"os"

	"go-blog/config"
	"go-blog/internal/database"
)

func main() {
	var (
		up      = flag.Bool("up", false, "Run all migrations")
		down    = flag.Bool("down", false, "Rollback one migration")
		version = flag.Bool("version", false, "Show current migration version")
		create  = flag.String("create", "", "Create new migration files")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	switch {
	case *up:
		if err := database.RunMigrations(cfg); err != nil {
			log.Fatal("Migration failed:", err)
		}
		log.Println("Migrations completed successfully")

	case *down:
		if err := database.RollbackMigrations(cfg); err != nil {
			log.Fatal("Rollback failed:", err)
		}
		log.Println("Rollback completed successfully")

	case *version:
		version, dirty, err := database.GetMigrationVersion(cfg)
		if err != nil {
			log.Fatal("Failed to get version:", err)
		}
		log.Printf("Current migration version: %d (dirty: %v)", version, dirty)

	case *create != "":
		log.Printf("Creating migration files for: %s", *create)
		log.Println("Use: migrate create -ext sql -dir migrations -seq", *create)

	default:
		flag.Usage()
		os.Exit(1)
	}
}
