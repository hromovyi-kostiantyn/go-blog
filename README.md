# Go Blog

A modern, full-stack blog platform built with Go (Gin) backend and Vue.js frontend.

## Features

### Backend (Go + Gin)
- **Authentication & Authorization**: JWT-based auth system
- **User Management**: Registration, login, profile management
- **Post Management**: Create, read, update, delete posts
- **Image Upload**: File upload with validation and storage
- **Like System**: Like/unlike posts
- **Search**: Full-text search across posts
- **Pagination**: Efficient data loading
- **Rate Limiting**: Protection against spam and abuse
- **Database Migrations**: Automated schema management
- **API Documentation**: RESTful API endpoints

### Frontend (Vue.js + TypeScript) (TODO finish)

## Tech Stack

### Backend
- **Go 1.25** - Programming language
- **Gin** - HTTP web framework
- **GORM** - ORM for database operations
- **PostgreSQL** - Primary database
- **JWT** - Authentication tokens
- **Docker** - Containerization
- **Air** - Hot reload for development

### Frontend
- **Vue.js 3** - Progressive JavaScript framework
- **TypeScript** - Type-safe JavaScript
- **Pinia** - State management
- **Vue Router** - Client-side routing
- **Tailwind CSS** - Utility-first CSS framework
- **Axios** - HTTP client
- **Vite** - Build tool and dev server

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Make (optional, for convenient commands)

### 1. Clone and Setup
```bash
git clone 
cd go-blog

# Copy environment file
cp .env.example .env

# Edit .env file with your settings
# Make sure to change JWT_SECRET to a secure 32+ character string
```

### 2. Start Services
```bash
# Start all services
make up

# Or with Docker Compose directly
docker compose up -d
```

### 3. Run Migrations
```bash
# Run database migrations
make migrate-up

# Or manually
docker compose exec backend migrate -path=./migrations -database "postgres://postgres:password@postgres:5432/go_blog?sslmode=disable" up
```

### 4. Seed Database (Optional)
```bash
# Add sample data
make db-seed
```
