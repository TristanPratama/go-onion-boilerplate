# Go Pragmatic "Dirty Onion" Boilerplate

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go)
![Framework](https://img.shields.io/badge/Framework-Gin-0078D6?style=flat-square)
![Database](https://img.shields.io/badge/Database-PostgreSQL-4169E1?style=flat-square&logo=postgresql)
![Cache](https://img.shields.io/badge/Cache-Redis-DC382D?style=flat-square&logo=redis)
![ORM](https://img.shields.io/badge/ORM-GORM-C42839?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

> A production-ready, pragmatically designed Golang REST API boilerplate. This project is built on the principles of **Clean/Onion Architecture** but intentionally introduces calculated compromises to optimize for development speed and maintainability in small-to-medium scale applications.

> **Note for Reviewers & Myself:** This boilerplate is a personal learning project. The goal is to implement a pragmatic, production-ready architecture in Go. I am open to all feedback, suggestions, and critiques to help improve my understanding and the quality of this codebase.

[API Docs](#-api-documentation) · [Architecture](#-architecture-the-dirty-onion-philosophy) · [Features](#-features) · [Getting Started](#-getting-started)

---

## ✨ Features

| Feature | Description |
|---|---|
| **Pragmatic Onion Architecture** | A "Dirty Onion" approach that balances architectural purity with development velocity by allowing ORM tags in the domain layer, perfect for small to medium-sized projects. |
| **Strict DTO Binding** | A multi-layered binding pipeline that **rejects unknown fields**, sanitizes inputs, and validates data to prevent mass assignment vulnerabilities and ensure data integrity. |
| **i18n Validation Messages** | Uses `go-playground/validator` with a built-in translation layer to provide user-friendly, multi-language error messages out-of-the-box without manual formatting. |
| **Double-Submit Cookie CSRF** | Stateful CSRF protection for web applications using the robust `gorilla/csrf` library, ensuring secure interactions for authenticated users. |
| **JWT & Refresh Tokens** | Secure and stateless authentication flow with short-lived access tokens and long-lived refresh tokens, stored securely in `HttpOnly` cookies. |
| **Rate Limiting** | Per-IP rate limiting middleware to protect your API from abuse and ensure fair usage. |
| **Dependency Injection Container** | A clean, layered container (`/internal/container`) for managing dependency wiring, making the application easy to initialize, understand, and test. |
| **Database Migrations** | Plain SQL-based migrations (`/internal/database/migration`) for predictable and version-controlled schema management. |
| **Comprehensive Testing** | Includes unit and integration tests with a focus on table-driven test cases for clarity and maintainability. Mocks are generated using `mockery`. |
| **Structured Logging** | Centralized and structured logging using `zerolog` for efficient, parseable logs in production environments. |
| **Graceful Shutdown** | The server listens for `SIGINT` and `SIGTERM` signals to shut down gracefully, ensuring all in-flight requests are completed. |
| **Swagger Documentation** | Automatically generated OpenAPI 3.0 documentation available at `/swagger/index.html`. |

---

## 🏛️ Architecture: The "Dirty Onion" Philosophy

Strict Clean Architecture dictates that the Domain layer must be completely isolated from external frameworks, including ORMs. While pure, this often leads to excessive boilerplate in Golang, forcing developers to write extensive mappers between `Domain Entities` and `Database Models`.

**Our Pragmatic Compromise:** We allow infrastructure-specific tags (like GORM tags) directly inside our `internal/domain` structs.

| Aspect | Pure Architecture | Pragmatic (This Boilerplate) |
|--------|------------------|------------------------------|
| **Domain Purity** | ✅ No framework tags | ⚠️ Has GORM tags |
| **Development Speed** | ❌ Slower (manual mapping) | ✅ Faster, less boilerplate |
| **Code Complexity** | ❌ More struct definitions | ✅ Less code, easier to read |
| **ORM Switching** | ✅ Easy | ⚠️ Requires refactoring domain |
| **Best For** | Enterprise/Large-Scale | **Small-to-Medium Scale** ✅ |



![System overflow](./dirty-onion-arch.png)

### The Golden Rule & Our Mitigation

> **Dependencies ALWAYS point inward.** Outer layers can depend on inner layers, but inner layers must NEVER depend on outer layers.

Even with GORM tags, we uphold this rule. The `usecase` layer depends only on `domain` interfaces, not on GORM.

To mitigate the risks of coupling the domain to the database (like mass assignment vulnerabilities), we enforce a strict rule: **NEVER bind incoming requests directly to domain entities.** Instead, we use dedicated Data Transfer Objects (DTOs) in the `internal/transport` layer.

```
Client Request (JSON) -> [Transport DTO] -> Usecase -> [Domain Entity] -> Repository
```

This creates a defensive barrier, ensuring that only the fields explicitly defined in our `request` DTOs can be mapped from client input.

---

## 📁 Project Structure & Sub-functions

The codebase is organized into `/cmd`, `/internal`, and `/pkg` following standard Go project layouts. The structure is designed to be self-documenting, with each directory having a clear and distinct responsibility.

```
go-onion-boilerplate/
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Environment configuration
├── docs/                        # Documentation (Swagger, ADRs)
├── internal/
│   ├── app/                     # Application bootstrap and server
│   ├── container/               # Dependency injection container
│   ├── database/
│   │   └── migration/           # SQL migration files
│   ├── domain/                  # Core business entities and interfaces
│   ├── handler/
│   │   ├── http/                # HTTP handlers
│   │   └── middleware/          # HTTP middleware
│   ├── mocks/                   # Generated mocks for testing
│   ├── repository/
│   │   ├── gorm/                # GORM implementation of repositories
│   │   └── redis/               # Redis implementation of repositories
│   ├── routes/                  # HTTP route definitions
│   ├── transport/
│   │   ├── request/             # Request DTOs
│   │   └── response/            # Response DTOs
│   └── usecase/                 # Business logic implementation
├── pkg/                         # Shared, reusable utility packages
│   ├── crypto/                  # Hashing and encryption
│   ├── httpserver/              # Generic HTTP server wrapper
│   ├── jwt/                     # JWT generation and validation
│   ├── logger/                  # Structured logger (zerolog)
│   ├── persistence/             # DB-agnostic helpers (e.g., pagination)
│   ├── postgres/                # PostgreSQL connection helper
│   ├── redis/                   # Redis connection helper
│   └── utils/                   # Core utilities (binding, validation, etc.)
├── .env.example                 # Example environment variables
├── Dockerfile
├── go.mod
├── Makefile
└── README.md
```

### `/cmd` - The Entry Point
*   **`cmd/app/main.go`**: The absolute entry point of the application. Its only job is to load configuration from `config` and invoke the application bootstrap process in `internal/app`. It contains zero business logic.

### `/config` - Configuration Management
*   **`config/config.go`**: Parses environment variables (from `.env` files or the OS environment) into a strongly-typed Go struct using the `cleanenv` library. This centralizes all configuration and ensures the application fails fast on startup if required variables are missing.

### `/docs` - API Documentation & Notes
*   Contains generated Swagger/OpenAPI files (`swagger.yaml`, `swagger.json`) for API documentation.
*   Also serves as a repository for project-specific technical notes and Architecture Decision Records (ADRs), such as the detailed explanations for CSRF protection, validation, and binding strategies.

### `/internal` - Private Application Code
This is where the core logic of your application lives. Following Go's convention, code in this directory cannot be imported by other projects, ensuring your internal logic is not unintentionally coupled to external modules.

*   **`/internal/domain` (The Core)**:
    *   **Purpose**: To define the "what" of your business—the fundamental entities and rules.
    *   **Contains**: Core business entities as Go structs (e.g., `User`, `Todo`) and the `interfaces` that define the contracts for repositories and use cases (e.g., `UserRepository`, `UserUsecase`).
    *   **Why**: This layer is the heart of the application. The interfaces ensure that the business logic (`usecase`) is completely decoupled from the implementation details of data storage (`repository`). The GORM tags are a pragmatic choice for development speed, a core tenet of the "Dirty Onion" philosophy.

*   **`/internal/transport` (The Defense Line)**:
    *   **Purpose**: To act as a dedicated layer for Data Transfer Objects (DTOs) that define the API's public contract.
    *   **Contains**: `request` and `response` structs. For example, `request.CreateUserRequest` defines the exact fields a client can send when creating a user.
    *   **Why**: This is a critical security and design pattern. Since our Domain structs contain database tags, we **never** expose them directly to the client. Transport DTOs decouple the API contract from the database schema and are our primary defense against mass assignment vulnerabilities. They allow the API shape to evolve independently of the internal data model.

*   **`/internal/handler` (The Interface Adapters)**:
    *   **Purpose**: To handle incoming requests from a specific delivery mechanism (in this case, HTTP) and translate them into application-specific commands.
    *   **Contains**: Gin HTTP handlers (`/http`) and shared middleware (`/middleware` like authentication, CORS, CSRF).
    *   **Why**: This layer is responsible for all protocol-specific concerns. It parses requests into `transport` DTOs, calls the appropriate `usecase` to perform the business logic, and formats the `transport` response DTOs back into an HTTP response (e.g., JSON). It knows nothing about the database, only how to orchestrate the flow of data in and out of the application.

*   **`/internal/usecase` (The Business Logic)**:
    *   **Purpose**: To orchestrate the application's business rules and workflows. This is where your features are implemented.
    *   **Contains**: Concrete implementations of the domain use case interfaces (e.g., `userUsecase`, `todoUsecase`).
    *   **Why**: This is where your actual business logic resides. A use case might coordinate data from multiple repositories, call domain services, handle caching, and execute the precise steps required to fulfill a business operation (e.g., "create a new user"). It depends only on the `domain` interfaces, making it completely independent of Gin, GORM, or any other framework.

*   **`/internal/repository` (The Data Access Layer)**:
    *   **Purpose**: To implement the data persistence and retrieval logic defined by the domain repository interfaces.
    *   **Contains**: Concrete repository implementations. This boilerplate provides examples for GORM (`/gorm`) and Redis (`/redis`).
    *   **Why**: This layer abstracts the database away from the rest of the application. The use cases simply call `userRepo.Create(user)`, without knowing or caring if the data is being stored in PostgreSQL, MySQL, or an in-memory store. This makes the system highly modular and easy to test, as you can swap the real repository with a mock.

*   **`/internal/container` (Dependency Injection)**:
    *   **Purpose**: To manage the instantiation and wiring of all dependencies in the application.
    *   **Contains**: A set of provider functions that build the application's components in a layered, logical order (`infrastructure.go` -> `repository.go` -> `usecase.go` -> `http.go`).
    *   **Why**: Instead of a monolithic `main.go` file where everything is initialized, this container provides a clean, readable, and maintainable way to construct the application. It makes the dependency graph explicit and simplifies integration testing by allowing easy replacement of components at the initialization stage.

*   **`/internal/app` (The Bootstrapper)**:
    *   **Purpose**: To initialize and run the application.
    *   **Contains**: The main application server logic, which includes setting up the Gin router, starting the HTTP server, and handling graceful shutdowns.
    *   **Why**: It acts as the conductor, taking all the constructed components from the `container` and starting the application's services. The graceful shutdown logic ensures that the application can terminate cleanly, finishing any in-flight requests before exiting.

### `/pkg` - Shared, Generic Libraries
This directory contains reusable packages that are not tied to the business domain of this specific project. They are generic enough that they could theoretically be extracted and published as independent libraries. **No business logic or domain-specific code should ever exist here.**

*   **`/pkg/postgres`, `/pkg/redis`**: Wrappers for database and cache connections, handling configuration, connection pooling, and retry logic.
*   **`/pkg/crypto`, `/pkg/jwt`**: Utilities for security-related operations like password hashing, data encryption, and JWT management.
*   **`/pkg/utils`**: A collection of the most critical common helpers. This is where the core logic for the strict binding pipeline, validation engine, and standardized API responses lives. It's the foundation of the application's request handling.
*   **`/pkg/persistence`**: Contains generic, database-agnostic utilities. The pagination helper is a key example, providing a reusable way to paginate results regardless of the underlying data source.

---

## 🛡️ Deep Dive: Strict Binding & Validation

To protect against mass assignment vulnerabilities and ensure the highest level of data integrity, this boilerplate employs a custom, multi-step binding and validation pipeline that goes far beyond what standard frameworks offer by default.

### The Problem: Why Default Binding is Insufficient and Risky

Gin's default `c.ShouldBindJSON()` is convenient but has a major security drawback: it **silently ignores unknown fields**. If a malicious user sends a request containing extra fields (e.g., `"is_admin": true` or `"balance": 99999`), the default binder will simply discard them without raising an error. This behavior can mask serious vulnerabilities and makes it impossible to enforce a strict API contract.

### The Solution: A Defense-in-Depth 4-Step Pipeline

Our custom `Binder.BindJSON()` method, located in `pkg/utils/binding.go`, enforces a strict, sequential pipeline for every incoming request. This ensures that by the time the data reaches your use case, it is guaranteed to be well-formed, sanitized, and fully validated.

```
┌──────────────────┐    ┌──────────────────┐      ┌──────────────────┐      ┌──────────────────┐
│ 1. Strict Check  │    │  2. Data Binding │      │  3. Sanitize     │      │  4. Validate     │
└──────────────────┘    └──────────────────┘      └──────────────────┘      └──────────────────┘
       │                          │                        │                        │
Reject if request        Use Gin's standard        Sanitize all string       Run business rule
has fields not in        binding to map data       fields to prevent         validation using
the request DTO.         to the struct.            XSS attacks.              `validator.v10`.
```

1.  **Step 1: Strict Field Check (The Gatekeeper)**
    *   **What it does**: Before any binding occurs, the raw request body is decoded into a generic `map[string]interface{}`. We then use Go's reflection to get a list of all allowed fields from the request DTO's `json` tags. The incoming map keys are compared against this allowlist.
    *   **Why it's critical**: If any field exists in the request that is not explicitly defined in the DTO struct, the request is **immediately rejected with a `422 Unprocessable Entity` error**. This single step completely eliminates the risk of mass assignment attacks and ensures that clients adhere strictly to the API contract.

2.  **Step 2: Data Binding**
    *   **What it does**: If the strict check passes, we proceed with Gin's standard `c.ShouldBindJSON()` to perform the actual data binding from the request body into the strongly-typed DTO struct.
    *   **Why it's separate**: We leverage the framework's battle-tested binding logic for type conversion and mapping, but only *after* we've confirmed the request's structure is valid.

3.  **Step 3: Input Sanitization**
    *   **What it does**: After the data is bound to the struct, we recursively walk through the struct's fields. Any field of type `string` is passed through a sanitization engine (using `bluemonday`) to strip potentially malicious HTML and script tags.
    *   **Why it's important**: This provides an automated, application-wide defense against Cross-Site Scripting (XSS) attacks. By sanitizing data *before* validation and processing, we ensure that no malicious content ever reaches the business logic or database.

4.  **Step 4: Business Rule Validation**
    *   **What it does**: Finally, the sanitized and bound struct is passed to our custom validator instance, which uses `go-playground/validator/v10`. This checks for standard rules like `required`, `min`, `max`, and `email`, as well as custom-defined rules like `password_secure`.
    *   **Why it's the final step**: Validation is performed on clean, sanitized, and correctly typed data. This ensures that the business logic can trust the inputs it receives.

This defense-in-depth approach provides multiple layers of protection and guarantees that your application's core logic only ever operates on data that is safe, expected, and valid.

### User-Friendly Validation Messages

A common pain point in API development is cryptic validation errors. This boilerplate solves that by integrating `go-playground/universal-translator`.

**Before (Default, Cryptic):**
`Key: 'CreateUserRequest.Password' Error:Field validation for 'Password' failed on the 'password_secure' tag`

**After (Translated, User-Friendly):**
`"field": "Password", "message": "Password must contain at least one uppercase letter, one lowercase letter, one number, and one special character"`

This translation is configured once in `pkg/utils/validate.go` and is automatically applied to all validation errors, providing a vastly superior experience for both developers consuming the API and end-users.

---

## 🚀 Getting Started

### Prerequisites
- Go 1.26+
- Docker & Docker Compose
- Make

### 1. Clone the repository
```sh
git clone https://github.com/your-username/go-onion-boilerplate.git
cd go-onion-boilerplate
```

### 2. Configuration
Copy the environment file and fill in your configuration details.
```sh
cp .env.example .env
```
> **Note:** Update `DB_SOURCE`, `REDIS_ADDR`, `JWT_SECRET_KEY`, etc., in the `.env` file.

### 3. Run the Application
This command will start the PostgreSQL and Redis containers using Docker Compose and then run the Go application.
```sh
make run
```
The API will be available at `http://localhost:8080`.

### 4. Run Database Migrations
To apply the latest database schema changes:
```sh
make migrate-up
```
To roll back the last migration:
```sh
make migrate-down
```

### 5. Run Tests
To run all unit and integration tests:
```sh
make test
```

### 6. Generate Mocks
If you add or change any repository or usecase interfaces, you must regenerate the mocks for testing.
```sh
make mock
```

---

## 🧪 Testing Philosophy: Modular, Parallel, and Readable

This boilerplate emphasizes a structured and efficient approach to testing, centered around the helpers found in `pkg/utils/test.go`. The goal is to make tests easy to write, read, and maintain, while also ensuring they run as quickly as possible.

### Core Principles

1.  **Table-Driven Tests**: We use the standard Go idiom of table-driven tests. The `utils.RunStepCases` function provides a generic runner that iterates through a slice of test cases, reducing boilerplate.

2.  **Modular Test Cases (`TestStepCase`)**: Instead of a single, monolithic test function, each case is a `struct` (`TestStepCase`) with distinct fields for each phase of the test:
    *   `Name`: A descriptive name for the test case.
    *   `Setup`: An "Arrange" function to prepare mocks and dependencies. This is where you define expected calls and return values.
    *   `Exec`: An "Act" function that executes the code being tested (e.g., calling a use case method).
    *   `Assert` / `AssertWithDeps`: A "Assert" function to validate the outcome, check the error, or inspect the state of mocks after the execution.

    This structure enforces the **Arrange-Act-Assert** pattern, making each test's purpose clear and self-contained.

3.  **Parallel Execution (`t.Parallel()`)**:
    *   **Why?**: To significantly speed up the test suite. Inside `utils.RunStepCases`, each test case (`t.Run(...)`) is immediately marked for parallel execution with `t.Parallel()`. This allows Go's test runner to execute multiple test cases concurrently, which is especially beneficial as the number of tests grows.
    *   **How it's safe**: Parallel execution is safe here because each test case is completely isolated. The `newDeps(t)` function passed to `RunStepCases` ensures that every test case gets its own fresh set of dependencies (like mock repositories and use cases). This prevents tests from interfering with each other and avoids race conditions.

### Example Test Flow

```go
// A simplified example from a use case test
func TestUserUsecase_Create(t *testing.T) {
	// Define dependencies for each test run
	type deps struct {
		userRepo *mocks.UserRepository
		// ... other mocks
	}

	cases := []utils.TestUsecaseStepCase[deps]{
		{
			Name: "Success",
			Setup: func(d deps) {
				// ARRANGE: Setup mock expectations
				d.userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, nil)
				d.userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(&domain.User{ID: 1}, nil)
			},
			Exec: func(ctx context.Context, d deps) error {
				// ACT: Execute the use case method
				uc := usecase.NewUserUsecase(d.userRepo, ...)
				_, err := uc.Create(ctx, &domain.User{Email: "test@example.com", ...})
				return err
			},
			Assert: func(t *testing.T, err error) {
				// ASSERT: Check the outcome
				require.NoError(t, err)
			},
		},
		// ... other cases like "Email already exists"
	}

	// Run all cases in parallel
	utils.RunUsecaseStepCases(t, cases, func(t *testing.T) deps {
		// This function creates a new set of mocks for each parallel test
		return deps{
			userRepo: mocks.NewUserRepository(t),
		}
	})
}
```

This approach results in a test suite that is not only fast but also highly readable and scalable.

---

## 🏁 Conclusion

This Go boilerplate is an opinionated but pragmatic implementation of Clean/Onion Architecture, tailored for the realities of developing small to medium-sized applications. It intentionally trades architectural purity for development velocity by adopting the "Dirty Onion" pattern, while simultaneously introducing robust safeguards like the strict DTO binding pipeline to maintain security and data integrity.

The goal is to provide a solid, production-ready foundation that is easy to understand, extend, and maintain. By establishing clear patterns for dependency injection, configuration, testing, and request handling, it allows developers to focus on writing business logic rather than reinventing the wheel.

Thank you for taking the time to review this project. I hope it serves as a useful reference or starting point for your own Go applications. All feedback is welcome!

---

## 📚 API Documentation

API documentation is generated using Swagger from the code comments. Once the application is running, you can access the interactive Swagger UI at:

**[http://{{base_url}}/swagger/index.html](http://{{base_url}}/swagger/index.html)**
