# 🚀 TaskFlow — High-Performance Project Management API

## 📌 Overview

TaskFlow is a robust RESTful API designed for managing complex project hierarchies and task lifecycles. Built with performance and developer experience in mind, it provides:

- ⚡ Instant statistical aggregates
- 🔐 Seamless user authentication
- 📊 Efficient task and project management

---

## 🛠 Tech Stack

- **Language:** Go 1.22+
- **Web Framework:** Gin Gonic
- **Database:** PostgreSQL 16
- **Infrastructure:** Docker & Docker Compose
- **Migrations:** golang-migrate
- **Authentication:** JWT (Stateless) + Bcrypt

---

## 🧱 Architecture

### 🔹 Clean Architecture (Layered)

The project follows strict separation of concerns:

- **Handler Layer**
    - Handles HTTP requests/responses
    - Performs input validation

- **Service Layer**
    - Core business logic
    - JWT generation
    - Bcrypt password hashing

- **Repository Layer**
    - Direct database interaction
    - Uses raw SQL with `pgx` for maximum control and performance

---

## ⚖️ Design Decisions & Tradeoffs

### ❌ No ORM
- Avoided tools like GORM/Ent
- Enables:
    - Fine-grained query optimization
    - Better indexing strategies
    - Avoidance of N+1 query issues

### 🔐 Stateless Authentication
- JWT-based authentication
- Benefits:
    - Horizontally scalable
    - No need for centralized session store (e.g., Redis)
    - O(1) verification time

### 🧪 Manual Testing Focus
- Prioritized feature completeness over automated tests
- Architecture remains fully testable for future expansion

## 🐳 Running Locally

This project is fully containerized. Only Docker is required.

    # 1. Clone the repository
    git clone https://github.com/THECHAMP95821/taskflow-parvmalhotra
    cd taskflow-parvmalhotra

    # 2. Build and start the environment
    docker compose up --build

📍 API will be available at:  
http://localhost:8080

---

## 🔄 Running Migrations

Migrations run automatically on container startup.

### Hard Reset (wipe data + re-run migrations)

    docker compose down -v
    docker compose up --build

---

## 🔑 Test Credentials

Pre-seeded user for quick testing:

- **Email:** parv@test.com
- **Password:** password@123  

## 📚 API Reference

### 🔐 User Management

| Endpoint          | Method | Description               | Complexity      |
|------------------|--------|---------------------------|-----------------|
| /auth/register   | POST   | Create a new account      | O(2^K) (Bcrypt) |
| /auth/login      | POST   | Authenticate and get JWT  | O(2^K) (Bcrypt) |

---

### 📂 Project & Task APIs

| Endpoint                      | Method | Description              | Complexity         |
|------------------------------|--------|--------------------------|--------------------|
| /api/projects                | GET    | List all user projects   | O(log N)           |
| /api/projects/:id/stats      | GET    | Task status distribution | O(N) (Single Scan) |
| /api/projects/:id/tasks      | GET    | Paginated task list      | O(1)               |
| /api/tasks/:id               | PATCH  | Update status/priority   | O(log N)           |

⚠️ **Note:**  
All `/api/*` routes require:

    Authorization: Bearer <token>

## 🚀 Future Improvements

If given more time, the following enhancements would be prioritized:

### 🧪 Automated Testing
- Integration tests using `httptest`
- Focus on auth middleware and handlers

### ⚡ Redis Caching
- Cache stats for large projects (10k+ tasks)
- Invalidate cache on task updates
- Achieve O(1) stats retrieval

### ✅ Input Validation
- Improve validation with detailed error messages
- Example: password complexity rules

### 🗑 Soft Deletes
- Replace hard deletes with `deleted_at`
- Enables:
    - Data recovery
    - Audit trails

## 📊 Performance Summary

| Operation           | Time Complexity | Space Complexity |
|--------------------|----------------|------------------|
| Password Hashing   | O(2^K)         | O(1)             |
| Stats Aggregation  | O(N)           | O(1)             |
| Task Lookup        | O(log N)       | O(S)             |
| Token Verification | O(1)           | O(1)             |

---

## 💡 Key Highlights

- ⚡ High-performance raw SQL queries
- 🧱 Clean, scalable architecture
- 🔐 Stateless JWT authentication
- 📦 Fully Dockerized setup
- 📊 Efficient aggregation strategies

---

## 📎 Repository

👉 https://github.com/THECHAMP95821/taskflow-parvmalhotra

