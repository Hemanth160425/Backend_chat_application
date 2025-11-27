# Go Backend API (Gin + PostgreSQL + Redis + Clean Architecture)

A production-style backend built in Go, following clean architecture principles and real-world engineering practices.  
This project includes authentication, CRUD modules, caching, migrations, Docker orchestration, and complete middleware stack.

## 🚀 Features

### Core Features
- User Authentication (JWT)
- Posts CRUD
- Todos CRUD
- Messaging System (send & fetch messages)
- User Profile Management
- DTO-based validation (Gin binding)
- Input sanitization

### Backend Architecture
- Router Layer (Gin)
- Middleware:
  - Trace ID injection
  - Structured request logging
  - Panic recovery
  - JWT authentication
  - Rate limiting
- Handler layer (input/output only)
- Service layer (business logic)
- Repository layer (SQL queries via sqlx)
- PostgreSQL as main database
- Redis for caching (cache + invalidation)
- Config loader using environment variables

### Reliability & Performance
- SQL migrations auto-run at startup
- Redis caching for expensive queries
- Cache invalidation on updates
- Rate limiting to prevent abuse
- Panic recovery to avoid server crashes
- Trace-ID for debugging distributed requests

### Deployment & Environment
- Dockerfile (multi-stage production build)
- docker-compose (API + PostgreSQL + Redis)
- Environment variable based configuration
- Ready for deployment on Railway/Fly.io

---

## 🛠️ Tech Stack

| Component     | Technology         |
|---------------|--------------------|
| Language      | Go (Golang)        |
| Framework     | Gin                |
| DB Layer      | PostgreSQL + sqlx  |
| Cache         | Redis              |
| Auth          | JWT                |
| Logging       | Custom middleware  |
| Deployment    | Docker & Railway   |

---

## 📂 Project Structure

/cache
/database
/handlers
/middleware
/migrations
/repository
/router
/services
/dto
/utils
main.go
Dockerfile
docker-compose.yml
README.md

yaml
Copy code

---

## 🧱 Clean Architecture Overview

Router → Middleware → Handler → Service → Repository → Database
↓
Redis

yaml
Copy code

- **Handlers** handle HTTP and validation  
- **Services** contain business logic  
- **Repositories** contain raw SQL  
- **Redis** accelerates read-heavy routes  
- **Migrations** ensure DB schema consistency  

---

## 🔐 Authentication

JWT authentication with:
- Login
- Register
- Middleware-protected routes
- Email extracted from JWT and injected into Gin context

---

## ⚡ Caching Logic (Redis)

This backend implements a real caching pattern:

1. Try cache  
2. If cache hit → return fast  
3. If cache miss → fetch from DB  
4. Save to Redis (5 minutes TTL)  
5. Invalidate on create/update/delete  

---

## 🧪 Rate Limiting

Custom per-IP middleware to prevent:
- brute-force attacks  
- abuse of endpoints  
- infinite frontend loops  

---

## 🐳 Docker Support

Develop locally with:

docker-compose up --build

yaml
Copy code

This starts:
- Go API  
- PostgreSQL  
- Redis  

All connected with shared networking.

---

## 🚀 Deployment (Railway)

### Required environment variables:

DATABASE_DSN=postgres://user:pass@host:port/dbname
REDIS_URL=redis://default:password@host:port
JWT_SECRET=your_secret

yaml
Copy code

The Dockerfile is production-ready for cloud deployment.

---

## 🗄️ Database Migrations

This project includes a lightweight migration engine:

- Reads SQL files from `/migrations`
- Applies them in order
- Tracks applied migrations in `schema_migrations`
- Auto-runs on startup

Example migration:

001_create_users.sql
002_create_posts.sql
003_create_todos.sql
004_create_messages.sql

yaml
Copy code

---

## 💡 Why This Project is Resume-Worthy

This backend demonstrates:
- real-world architecture  
- production-style middleware  
- migrations  
- caching  
- clean error handling  
- Dockerized environment  
- secure JWT auth  
- rate-limiting  
- deep understanding of backend systems  

It mirrors how modern companies build internal APIs.

---

## 👤 Author

Backend Developer passionate about:
- Go
- Backend systems
- Distributed systems
- Building scalable products
- Becoming a founder-level engineer

---

## 📈 Next Steps

Upcoming expansions:
- Role-based authorization
- WebSockets (real-time chat)
- Feed algorithm for posts
- A second full backend project (Project 2)
