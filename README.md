# Go Onion Boilerplate

A pragmatic implementation of **Clean Architecture / Onion Architecture** for Go projects, designed for small to medium-scale applications.

---

## 📐 Architecture Overview

This boilerplate follows the **Onion Architecture** pattern with a pragmatic approach, balancing architectural purity with development efficiency.

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Infrastructure Layer                             │
│  (Database, External APIs, Frameworks, UI)                              │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                      Application Layer                           │    │
│  │  (Use Cases, Application Services)                              │    │
│  │  ┌─────────────────────────────────────────────────────────┐    │    │
│  │  │                    Domain Layer                          │    │    │
│  │  │  (Entities, Repository Interfaces, Domain Services)     │    │    │
│  │  │  ┌─────────────────────────────────────────────────┐    │    │    │
│  │  │  │              Core/Entity Layer                   │    │    │    │
│  │  │  │  (Entities, Value Objects, Business Rules)      │    │    │    │
│  │  │  └─────────────────────────────────────────────────┘    │    │    │
│  │  └─────────────────────────────────────────────────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────┘

                    Dependency Rule: → Points INWARD only
```

### The Golden Rule
> **Dependencies ALWAYS point inward.** Outer layers can depend on inner layers, but inner layers must NEVER depend on outer layers.

---

## 📁 Project Structure

```
go-onion-boilerplate/
│
├── cmd/                                    # Application entry points
│   └── api/
│       └── main.go                        # Main application
│
├── config/                                 # Configuration
│   └── config.go
│
├── pkg/                                    # GENERIC, REUSABLE LIBRARIES
│   ├── cache/                             # Redis client creation
│   │   └── redis.go
│   ├── crypto/                            # Encryption utilities
│   │   └── crypto.go
│   ├── httpserver/                        # HTTP server wrapper
│   │   ├── server.go
│   │   └── options.go
│   ├── jwt/                               # JWT utilities
│   │   └── jwt.go
│   ├── logger/                            # Logging utilities
│   │   └── logger.go
│   ├── postgres/                          # PostgreSQL connection
│   │   ├── postgres.go
│   │   └── options.go
│   └── utils/                             # Common utilities
│       ├── binding.go                     # Request binding with sanitization
│       ├── pagination.go                  # Pagination helper
│       ├── response.go                    # Response formatter
│       ├── validate.go                    # Validation utilities
│       ├── constant/
│       │   ├── constant.go
│       │   └── errors.go
│       └── helper/
│           └── sanitize.go                # Input sanitization
│
├── internal/                              # PROJECT-SPECIFIC CODE
│   │
│   ├── domain/                            # CORE DOMAIN LAYER
│   │   ├── user.go                        # User entity + interfaces
│   │   └── todo.go                        # Todo entity + interfaces
│   │
│   ├── usecase/                           # APPLICATION LAYER
│   │   ├── user_usecase.go
│   │   └── todo_usecase.go
│   │
│   ├── repository/                        # DATA ACCESS LAYER
│   │   ├── gorm/
│   │   │   ├── user_repository.go
│   │   │   └── todo_repository.go
│   │   └── redis/
│   │       └── redis_repository.go
│   │
│   ├── handler/                           # DELIVERY LAYER
│   │   ├── http/
│   │   │   └── user_handler.go
│   │   ├── middleware/
│   │   └── routes/
│   │       └── v1.go
│   │
│   ├── transport/                         # DTOs
│   │   ├── request/
│   │   │   └── user_request.go
│   │   └── response/
│   │
│   ├── migration/                         # Database migrations
│   │   ├── 000001_create_users_table.up.sql
│   │   ├── 000001_create_users_table.down.sql
│   │   ├── 000002_create_todos_table.up.sql
│   │   └── 000002_create_todos_table.down.sql
│   │
│   └── app/                               # Application bootstrap
│       └── app.go
│
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

---

## 🏛️ Layer Responsibilities

### 1. Domain Layer (`internal/domain/`)

The **innermost layer** containing:
- **Entities**: Core business objects with attributes
- **Repository Interfaces**: Data access contracts
- **Usecase Interfaces**: Business logic contracts

```go
// domain/user.go
package domain

type User struct {
    ID        uint64         `gorm:"primaryKey" json:"id"`
    Email     string         `gorm:"uniqueIndex" json:"email"`
    Password  string         `json:"-"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Repository Interface - defines WHAT, not HOW
type UserRepository interface {
    Create(ctx context.Context, user *User) (*User, error)
    FindByID(ctx context.Context, id uint64) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uint64) error
    List(ctx context.Context, config *utils.PaginationConfig) (*utils.PaginationResult, error)
}

// Usecase Interface - defines business operations
type UserUsecase interface {
    Create(ctx context.Context, user *User) (*User, error)
    FindByID(ctx context.Context, id uint64) (*User, error)
    // ...
}
```

#### Pragmatic Approach: GORM Tags in Domain

Following Uncle Bob's principle:
> *"Architecture is about intent, not about frameworks. Use pragmatism."*

For **small to medium-scale projects**, keeping GORM tags in domain entities is an acceptable trade-off:

| Aspect | Pure Architecture | Pragmatic (This Boilerplate) |
|--------|------------------|------------------------------|
| Domain purity | ✅ No framework tags | ⚠️ Has GORM tags |
| Development speed | ❌ Slower (manual mapping) | ✅ Faster |
| Code complexity | ❌ More boilerplate | ✅ Less code |
| ORM switching | ✅ Easy | ⚠️ Requires refactoring |
| **Best for** | Enterprise/Large | **Small-Medium** ✅ |

---

### 2. Usecase Layer (`internal/usecase/`)

Contains **business logic** and orchestrates domain operations:

```go
// usecase/user_usecase.go
package usecase

type userUsecase struct {
    userRepo domain.UserRepository
    cache    *cache.RedisCache
}

func NewUserUsecase(userRepo domain.UserRepository, cache *cache.RedisCache) domain.UserUsecase {
    return &userUsecase{
        userRepo: userRepo,
        cache:    cache,
    }
}

func (uc *userUsecase) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
    // Business logic here
    // - Validate business rules
    // - Hash password
    // - Create user
    // - Invalidate cache
    
    createdUser, err := uc.userRepo.Create(ctx, user)
    if err != nil {
        return nil, err
    }
    
    _ = uc.cache.Delete(ctx, constant.Users)
    return createdUser, nil
}
```

**Key points:**
- Depends only on **domain interfaces**
- Contains **business rules validation**
- Orchestrates **multiple repository calls**
- Handles **caching logic**

---

### 3. Repository Layer (`internal/repository/`)

**Implements** domain interfaces with specific data sources:

```go
// repository/gorm/user_repository.go
package gorm

type userRepo struct {
    db *gorm.DB
}

func NewUserRepo(db *gorm.DB) domain.UserRepository {
    return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
    if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
        return nil, err
    }
    return user, nil
}

func (r *userRepo) List(ctx context.Context, config *utils.PaginationConfig) (*utils.PaginationResult, error) {
    var users []domain.User
    
    // Set searchable columns
    config.SearchCols = []string{"email"}
    
    // Validate sort fields
    allowedSortFields := map[string]string{
        "id":         "id",
        "email":      "email",
        "created_at": "created_at",
    }
    config.ValidateSort(allowedSortFields)
    
    query := r.db.WithContext(ctx).Model(&domain.User{})
    return utils.Paginate(query, config, &users)
}
```

**Key points:**
- Implements **domain repository interfaces**
- Contains **database-specific logic**
- Handles **pagination at repository level** (best practice)
- Validates **sort fields** to prevent SQL injection

---

### 4. Handler Layer (`internal/handler/`)

Handles **HTTP requests** and delegates to usecases:

```go
// handler/http/user_handler.go
package http

type UserHandler struct {
    userUsecase domain.UserUsecase
    binder      *utils.Binder
    logger      logger.Interface
}

func NewUserHandler(
    router *gin.RouterGroup,
    userUsecase domain.UserUsecase,
    binder *utils.Binder,
    logger logger.Interface,
) {
    h := &UserHandler{
        userUsecase: userUsecase,
        binder:      binder,
        logger:      logger,
    }

    router.POST("/users", h.Create)
    router.GET("/users", h.List)
    router.GET("/users/:id", h.GetByID)
}

func (h *UserHandler) Create(c *gin.Context) {
    var req request.CreateUserRequest
    
    if err := h.binder.BindJSON(c, &req); err != nil {
        utils.ResponseValidationError(c, utils.FormatBindingError(err))
        return
    }
    
    user := &domain.User{
        Email:    req.Email,
        Password: req.Password,
    }
    
    result, err := h.userUsecase.Create(c.Request.Context(), user)
    if err != nil {
        utils.ResponseInternalServerError(c, "Failed to create user")
        return
    }
    
    utils.ResponseCreated(c, result)
}
```

---

### 5. Transport Layer (`internal/transport/`)

Contains **DTOs** for request/response:

```go
// transport/request/user_request.go
package request

type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}

type ListUserRequest struct {
    Page    int    `form:"page" binding:"omitempty,min=1"`
    Limit   int    `form:"limit" binding:"omitempty,min=1,max=100"`
    Keyword string `form:"keyword" binding:"omitempty,max=100"`
    Sort    string `form:"sort" binding:"omitempty"`
    Order   string `form:"order" binding:"omitempty,oneof=asc desc"`
}
```

---

## 🔧 Utilities (`pkg/utils/`)

### Request Binding with Sanitization

```go
// Binding flow: Strict Check → Bind → Sanitize → Validate

func (b *Binder) BindJSON(c *gin.Context, obj interface{}) error {
    // 1. Check for unknown fields (mass assignment protection)
    if err := StrictBodyBinding(c, obj); err != nil {
        return err
    }
    
    // 2. Bind JSON to struct
    if err := c.ShouldBindJSON(obj); err != nil {
        return err
    }
    
    // 3. Sanitize all string fields (XSS protection)
    val := reflect.ValueOf(obj)
    helper.RecursiveSanitize(val.Elem())
    
    // 4. Validate struct
    if err := b.validator.Struct(obj); err != nil {
        return err
    }
    
    return nil
}
```

**Features:**
- ✅ **Mass Assignment Protection**: Detects unknown fields
- ✅ **XSS Protection**: Recursive HTML sanitization
- ✅ **Type Validation**: Using go-playground/validator
- ✅ **Custom Messages**: User-friendly error messages

### Pagination

```go
// Pagination at repository layer (best practice)
func Paginate(query *gorm.DB, config *PaginationConfig, result interface{}) (*PaginationResult, error) {
    config.ValidateAndSetDefaults()
    
    // Apply search
    if config.Keyword != "" && len(config.SearchCols) > 0 {
        query = ApplySearch(query, config.Keyword, config.SearchCols)
    }
    
    // Count total
    var total int64
    query.Count(&total)
    
    // Apply pagination and sorting
    query.Order(config.Sort + " " + config.Order).
        Offset(config.GetOffset()).
        Limit(config.Limit).
        Find(result)
    
    return &PaginationResult{
        Data: result,
        Meta: &MetaData{
            CurrentPage: int64(config.Page),
            PerPage:     int64(config.Limit),
            TotalPages:  calculateTotalPages(total, config.Limit),
            TotalCount:  total,
        },
    }, nil
}
```

**Why pagination at repository layer?**

| Aspect | Repository Layer ✅ | Usecase Layer ❌ |
|--------|---------------------|------------------|
| Separation of Concerns | Data access logic | Business logic leak |
| Database Independence | Usecase doesn't know DB | Usecase knows DB details |
| Testability | Easy to mock | Hard to test query logic |
| Schema Knowledge | Repository knows columns | Usecase shouldn't know |

### Response Formatting

```go
// Consistent response structure
type Response struct {
    Status  int         `json:"status"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Errors  interface{} `json:"errors,omitempty"`
    Meta    *MetaData   `json:"meta,omitempty"`
}

// Usage
utils.ResponseSuccess(c, user)
utils.ResponseCreated(c, user)
utils.ResponsePagination(c, users, meta)
utils.ResponseValidationError(c, errors)
utils.ResponseNotFound(c, "User not found")
utils.ResponseUnauthorized(c, "Invalid token")

// File responses
utils.ResponseFileAttachment(c, buffer, "report.xlsx")  // Download
utils.ResponseFileInline(c, buffer, "document.pdf")     // View in browser
```

---

## 🗄️ Database Migrations

Using `golang-migrate`:

```sql
-- 000001_create_users_table.up.sql
CREATE TABLE IF NOT EXISTS users(
    id BIGSERIAL NOT NULL PRIMARY KEY,
    email VARCHAR NOT NULL UNIQUE,
    password VARCHAR NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- 000002_create_todos_table.up.sql
CREATE TABLE IF NOT EXISTS todos (
    id BIGSERIAL NOT NULL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR NOT NULL,
    description TEXT NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_todos_user_id FOREIGN KEY (user_id) 
        REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_todos_user_id ON todos(user_id);
```

**Commands:**
```bash
# Create migration
make migration-create name=create_users_table

# Run migrations
make migration-up

# Rollback migrations
make migration-down
```

---

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL
- Redis (optional)

### Installation

```bash
# Clone repository
git clone https://github.com/yourusername/go-onion-boilerplate.git
cd go-onion-boilerplate

# Copy environment file
cp .env.example .env

# Install dependencies
go mod tidy

# Run migrations
make migration-up

# Run server
make run-server
```

### Environment Variables

```env
# App Configuration
APP_NAME=go-onion-boilerplate
APP_VERSION=1.0.0
APP_MODE=development

# HTTP Server
API_PORT=8081
JWT_SECRET=your-super-secret-key

# Database
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=myapp
DB_POOL_MAX=10

# Logging
LOG_LEVEL=debug
```

---

## 📊 Dependency Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                                                                          │
│                              pkg/ (Generic)                              │
│  ┌────────────────────────────────────────────────────────────────┐     │
│  │  logger  │  postgres  │  httpserver  │  utils (response, etc) │     │
│  └────────────────────────────────────────────────────────────────┘     │
│                                  │                                       │
│                                  ▼ imported by                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                        internal/                                  │   │
│  │                                                                   │   │
│  │   ┌─────────────────────────────────────────────────────────┐    │   │
│  │   │                   domain/ (Core)                         │    │   │
│  │   │  ┌─────────┐  ┌──────────────┐  ┌────────────────┐      │    │   │
│  │   │  │ Entities│  │ Repository   │  │   Usecase      │      │    │   │
│  │   │  │         │  │ Interfaces   │  │   Interfaces   │      │    │   │
│  │   │  └─────────┘  └──────────────┘  └────────────────┘      │    │   │
│  │   └─────────────────────────▲───────────────────────────────┘    │   │
│  │                             │                                     │   │
│  │              ┌──────────────┼──────────────┐                     │   │
│  │              │              │              │                      │   │
│  │   ┌──────────┴───────┐  ┌──┴────────────┐  ┌──────────────────┐  │   │
│  │   │    usecase/      │  │  repository/  │  │    handler/      │  │   │
│  │   │ (business logic) │  │(data access)  │  │ (HTTP handlers)  │  │   │
│  │   │                  │  │               │  │                  │  │   │
│  │   │ depends: domain  │  │depends: domain│  │ depends: usecase │  │   │
│  │   └──────────────────┘  └───────────────┘  └──────────────────┘  │   │
│  │                                                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## ✅ Architecture Compliance

| Criteria | Score | Notes |
|----------|-------|-------|
| Layer Separation | 9/10 | Clear boundaries |
| Dependency Rule | 9/10 | Dependencies point inward |
| Dependency Inversion | 8/10 | Interfaces in domain |
| Framework Independence | 6/10 | GORM coupled (acceptable for scale) |
| Testability | 8/10 | Interfaces enable mocking |
| Pragmatism | 10/10 | Right balance for small-medium projects |
| **Overall** | **8.3/10** | Production ready |

---

## 🔑 Key Takeaways

1. **Dependency Rule**: Always point inward
2. **Interface in Domain**: Define contracts, implement elsewhere
3. **Pragmatism over Purity**: GORM tags in domain is OK for small-medium projects
4. **Pagination in Repository**: Keep data access logic where it belongs
5. **Binding Flow**: Strict → Bind → Sanitize → Validate
6. **Consistent Responses**: Use structured response helpers

---

## 📚 References

- [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Onion Architecture by Jeffrey Palermo](https://jeffreypalermo.com/2008/07/the-onion-architecture-part-1/)
- [Go Project Layout](https://github.com/golang-standards/project-layout)

---

## 📄 License

MIT License - feel free to use this boilerplate for your projects.
