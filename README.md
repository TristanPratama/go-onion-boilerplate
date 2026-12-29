# Go Pragmatic "Dirty Onion" Boilerplate

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go)
![Framework](https://img.shields.io/badge/Framework-Gin-0078D6?style=flat-square)
![Database](https://img.shields.io/badge/Database-PostgreSQL-4169E1?style=flat-square&logo=postgresql)
![Cache](https://img.shields.io/badge/Cache-Redis-DC382D?style=flat-square&logo=redis)
![ORM](https://img.shields.io/badge/ORM-GORM-C42839?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

> A pragmatically designed Golang REST API boilerplate. This project is built on the principles of **Clean/Onion Architecture** but intentionally introduces calculated compromises to optimize for development speed and maintainability in small-to-medium scale applications.

> **Note for Reviewers & Myself:** This boilerplate is a personal learning project. The goal is to implement a pragmatic architecture in Go. I am open to all feedback, suggestions, and critiques to help improve my understanding and the quality of this codebase.

[Architecture](#architecture) · [Project Structure](#structure) · [Binding & Validation](#binding) · [Testing Philosophy](#testing) · [Getting Started](#setup) · [API Docs](#api)

---

## ✨ Features

| Feature | Description |
|---|---|
| **Pragmatic Onion Architecture** | The "Dirty Onion" approach keeps business rules independent of the database while reusing domain structs where the API and business model agree. |
| **Strict DTO Binding** | Reject unknown top-level JSON fields, bind to dedicated request structs and validate the values clients actually sent. |
| **Validation Messages** | English translations for built-in and custom rules through `go-playground/validator` and `universal-translator`. |
| **Optional CSRF Protection** | A signed HttpOnly cookie, a matching request header and explicit origin checks for browser clients. |
| **Bearer JWT** | Sign in for an access token. The parser checks the signing method, signature, issuer and expiration. |
| **Rate Limiting** | Per-IP rate limiting middleware to protect your API from abuse and ensure fair usage. |
| **Dependency Injection Container** | A clean, layered container (`/internal/container`) for managing dependency wiring, making the application easy to initialize, understand, and test. |
| **Database Migrations** | Plain SQL-based migrations (`/internal/database/migration`) for predictable and version-controlled schema management. |
| **Comprehensive Testing** | Includes unit and integration tests with a focus on table-driven test cases for clarity and maintainability. Mocks are generated using `mockery`. |
| **Structured Logging** | Centralized and structured logging using `zerolog` for efficient, parseable logs in production environments. |
| **Graceful Shutdown** | On `SIGINT` or `SIGTERM`, the server gives in-flight requests time to finish before the shutdown deadline. |
| **Swagger Documentation** | Generate Swagger 2.0 from Go comments and explore it at `/swagger/index.html` in development. |

---

<a id="architecture"></a>

## 🏛️ Architecture: The "Dirty Onion" Philosophy

In a strict Onion Architecture, the domain stays independent of frameworks, including the ORM. In Go, that often means defining separate domain entities and database models and writing mappers between the two. For a small feature, how much of that separation is worth the extra code?

**Our Pragmatic Compromise**

In the original version of this boilerplate, we put GORM tags directly on `User` and `Todo`. For a small CRUD application, this meant one struct could serve both the use case and the database. Adding a field took one change, with no extra mapper to maintain. The trade-off was visible in every entity that carried database metadata.

Soft deletion gives us a concrete example of the cost. The domain used to import GORM just to express `gorm.DeletedAt`. A use case only needs to know when a record was deleted. The repository needs to know how GORM excludes that record from a query. Today, [the GORM adapter](internal/repository/gorm/models.go) owns the row structs and the mapping, and the domain uses `*time.Time`.

We still make that trade-off at other boundaries. Look at [`domain.User`](internal/domain/user.go). It carries JSON and Swagger tags, and a handler can return it inside the standard response envelope. We save a response struct and a mapper. The cost is that adding an exported field can change what the API returns. That's why `Password` has `json:"-"` and why reviewing the response shape matters.

| Decision | What we gain | What we have to maintain |
|---|---|---|
| Separate HTTP request DTOs | Each operation accepts only the fields a client may supply. | The handler maps fields into an input or entity. |
| Reuse domain entities for simple responses | A small CRUD feature needs fewer types. | Changes to JSON tags and exported fields need an API review. |
| Keep GORM rows in the repository | Database conventions stay local to the adapter. | Row and entity mappings must evolve together. |
| Define interfaces where the application needs them | A use case can run with mocks or another adapter. | The container wires each implementation explicitly. |

A practical question for each new feature is **what needs to change independently?** If a public profile should expose fewer fields than an account owner can see, that is a good reason to introduce a dedicated response DTO.

![Dirty Onion architecture diagram](./dirty-onion-arch.png)

*The diagram illustrates the original design. The current persistence boundary is described above.*

### The Golden Rule & Our Mitigation

> **Dependencies ALWAYS point inward.** Outer layers can depend on inner layers, but inner layers must NEVER depend on outer layers.

A request travels from the handler to a use case and eventually to a repository. The source code dependencies tell a different story. The use case calls `domain.TodoRepository`, and the GORM adapter implements that interface. The [container](internal/container/usecase.go) is where the two meet.

**Never bind incoming requests directly to domain entities.** Consider what happens when a user creates a Todo.

```text
POST /api/v1/todo
      |
      v
CreateTodoReq  +  authenticated user ID
      |
      v
domain.Todo  ->  TodoUsecase.Create  ->  domain.TodoRepository.Create
                                               |
                                               v
                                         GORM todoRow
```

1. [`CreateTodoReq`](internal/transport/request/todo_request.go) accepts `title`, `description` and `completed`. The client cannot choose the owner.
2. [The handler](internal/handler/http/todo_handler.go) takes the user ID from the authenticated context and constructs the Todo.
3. [The use case](internal/usecase/todo_usecase.go) delegates creation to the repository. This method is deliberately small. A rule such as a per-user limit on open Todos would belong here.
4. [The repository](internal/repository/gorm/todo_repo.go) maps the entity to a row. Subsequent reads, updates and deletes include the owner ID in the query.

This is the distinction between **which fields a caller may send** and **which records a caller may access**. A strict DTO addresses the first question. The owner-scoped query addresses the second.

---

<a id="structure"></a>

## 📁 Project Structure & Sub-functions

The codebase is organized into `/cmd`, `/internal`, and `/pkg` following standard Go project layouts. The structure is designed to be self-documenting, with each directory having a clear and distinct responsibility.

```
go-onion-boilerplate/
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Environment configuration
├── docs/                        # Documentation (Swagger and hardening notes)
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
│   ├── testutil/                # Shared test runners and fixtures
│   ├── transport/
│   │   ├── request/             # Request DTOs
│   │   └── response/            # Response DTOs
│   └── usecase/                 # Business logic implementation
├── pkg/                         # Shared, reusable utility packages
│   ├── crypto/                  # Hashing and encryption
│   ├── httpserver/              # Generic HTTP server wrapper
│   ├── jwt/                     # JWT generation and validation
│   ├── logger/                  # Structured logger (zerolog)
│   ├── persistence/             # GORM pagination helpers
│   ├── postgres/                # PostgreSQL connection helper
│   ├── redis/                   # Redis connection helper
│   └── utils/                   # Core utilities (binding, validation, etc.)
├── .env.example                 # Example environment variables
├── compose.yaml                 # Local PostgreSQL and Redis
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
*   [Hardening notes](docs/hardening.md) record the baseline, changes and verification results.

### `/internal` - Private Application Code
This is where the core logic of your application lives. Following Go's convention, code in this directory cannot be imported by other projects, ensuring your internal logic is not unintentionally coupled to external modules.

*   **`/internal/domain` (The Core)**:
    *   **Purpose**: To define the "what" of your business—the fundamental entities and rules.
    *   **Contains**: Core business entities as Go structs (e.g., `User`, `Todo`) and the `interfaces` that define the contracts for repositories and use cases (e.g., `UserRepository`, `UserUsecase`).
    *   **Why**: A use case can express a business operation in terms of `User`, `Todo` and repository contracts. The domain imports only standard library packages.

*   **`/internal/transport` (The Defense Line)**:
    *   **Purpose**: To act as a dedicated layer for Data Transfer Objects (DTOs) that define the API's public contract.
    *   **Contains**: `request` and `response` structs. For example, `request.CreateUserReq` defines the exact fields a client can send when creating a user.
    *   **Why**: The client may change a Todo title, but the server assigns its ID and owner. A request DTO makes that distinction explicit. The response package describes the API envelopes for Swagger.

*   **`/internal/handler` (The Interface Adapters)**:
    *   **Purpose**: To handle incoming requests from a specific delivery mechanism (in this case, HTTP) and translate them into application-specific commands.
    *   **Contains**: Gin HTTP handlers (`/http`) and shared middleware (`/middleware` like authentication, CORS, CSRF).
    *   **Why**: This is where HTTP concerns belong. For example, the handler maps `SignUpReq` into `domain.SignUpInput`, then translates a domain conflict into HTTP 409.

*   **`/internal/usecase` (The Business Logic)**:
    *   **Purpose**: To orchestrate the application's business rules and workflows. This is where your features are implemented.
    *   **Contains**: Concrete implementations of the domain use case interfaces (e.g., `userUsecase`, `todoUsecase`).
    *   **Why**: A use case coordinates steps across dependencies. Signup checks the email, hashes the password and creates the user. The user use case defines the small `UserCache` interface it needs. Both can be tested without a running database or cache.

*   **`/internal/repository` (The Data Access Layer)**:
    *   **Purpose**: To implement the data persistence and retrieval logic defined by the domain repository interfaces.
    *   **Contains**: Concrete repository implementations. This boilerplate provides examples for GORM (`/gorm`) and Redis (`/redis`).
    *   **Why**: This layer abstracts the database away from the rest of the application. The use cases simply call `userRepo.Create(ctx, user)`, without knowing or caring if the data is being stored in PostgreSQL, MySQL, or an in-memory store. This makes the system highly modular and easy to test, as you can swap the real repository with a mock.

*   **`/internal/container` (Dependency Injection)**:
    *   **Purpose**: To manage the instantiation and wiring of all dependencies in the application.
    *   **Contains**: A set of provider functions that build the application's components in a layered, logical order (`infrastructure.go` -> `service.go` -> `usecase.go` -> `http.go`).
    *   **Why**: Instead of a monolithic `main.go` file where everything is initialized, this container provides a clean, readable, and maintainable way to construct the application. It makes the dependency graph explicit and simplifies integration testing by allowing easy replacement of components at the initialization stage.

*   **`/internal/app` (The Bootstrapper)**:
    *   **Purpose**: To initialize and run the application.
    *   **Contains**: The main application server logic, which includes setting up the Gin router, starting the HTTP server, and handling graceful shutdowns.
    *   **Why**: It acts as the conductor, taking all the constructed components from the `container` and starting the application's services. The graceful shutdown logic ensures that the application can terminate cleanly, finishing any in-flight requests before exiting.

### `/pkg` - Shared, Generic Libraries
This directory groups helpers shared across features. Keep business rules in the domain and use cases. Check each helper’s dependencies before extracting it into another project.

*   **`/pkg/postgres`, `/pkg/redis`**: Wrappers for database and cache connections, handling configuration, connection pooling, and retry logic.
*   **`/pkg/crypto`, `/pkg/jwt`**: Utilities for security-related operations like password hashing, data encryption, and JWT management.
*   **`/pkg/utils`**: A collection of the most critical common helpers. This is where the core logic for the strict binding pipeline, validation engine, and standardized API responses lives. It's the foundation of the application's request handling.
*   **`/pkg/persistence`**: Shares the GORM pagination query across repositories. It uses the domain pagination types, so the helper currently depends on both GORM and this project.

---

<a id="binding"></a>

## 🛡️ Deep Dive: Strict Binding & Validation

### The Problem: Why Default Binding is Insufficient and Risky

Suppose a client sends this request to `POST /api/v1/todo`.

```json
{
  "title": "Review the pull request",
  "description": "Check the ownership query",
  "user_id": 42
}
```

By default, Gin's JSON binder silently ignores keys that have no matching field in the target struct. With `CreateTodoReq`, the caller might think the assignment succeeded. Binding directly to `domain.Todo` introduces a different problem. It already has a `UserID` field, so the binder could populate it.

We want a client to know immediately when it sends a field outside the contract. Here the API returns **422** for `user_id`. Remove that key and the handler supplies the owner from the authenticated context.

### The Solution: A Defense-in-Depth 4-Step Pipeline

```text
Request body  ->  Size limit  ->  Strict field check  ->  Data binding  ->  Validation
                     413                422                   422              422
```

1. **Bound the body before parsing.** [BodyLimit](internal/handler/middleware/body.go) enforces a default of 1 MiB, including for chunked requests. This matters because strict JSON binding reads the body twice.
2. **Check the fields.** [StrictBodyBinding](pkg/utils/binding.go) decodes a map and compares its top-level keys with the DTO's `json` tags. The allowed field names are cached. If you add nested objects, review their validation separately.
3. **Bind to the request DTO.** Gin's `ShouldBindJSON` handles type conversion. In `UpdateTodoReq`, `Completed` is a `*bool`. An omitted field leaves it nil, while `"completed": false` explicitly reopens the Todo. A plain `bool` would lose that distinction.
4. **Validate the typed values.** [The validator](pkg/utils/validate.go) applies rules such as `required`, `email` and `password_secure`. Rules that need stored data, such as email uniqueness, still need enforcement in the database. Two signups can pass the same lookup before either inserts a row.

### Why the binder preserves strings

An earlier version recursively stripped HTML from every string. That changed the meaning of valid input. A password containing `<tag>` must reach bcrypt intact, and a URL such as `https://example.com/?a=1&b=2` must keep its query string. Validate each field according to its purpose and escape text when rendering it into HTML. [The binding regression test](pkg/utils/binding_test.go) covers both examples.

### User-Friendly Validation Messages

A common pain point in API development is cryptic validation errors. This boilerplate integrates `go-playground/universal-translator` with the validator. For example, when signup fails the `password_secure` rule, the client sees the JSON field name and the English translation.

```json
{
  "field": "password",
  "tag": "password_secure",
  "message": "password must be at least 8 characters, at most 72 bytes and contain at least one uppercase, one lowercase, and one number"
}
```

The translation is configured once in [`pkg/utils/validate.go`](pkg/utils/validate.go). Validation responses omit the submitted value so a rejected password stays out of the error body.

---

<a id="setup"></a>

## 🚀 Getting Started

### Prerequisites

Install Go 1.26.12 or a compatible patched Go 1.26 toolchain, GNU Make,
Docker Compose v2 and Python 3. Clone the repository and enter the project directory.

```sh
git clone https://github.com/TristanPratama/go-onion-boilerplate.git
cd go-onion-boilerplate
```

### Configure the application, migrate and run

From a clean clone, run the following.
The first command creates a new .env with four independent random values.
It refuses to overwrite an existing file.

```sh
python -c "import pathlib,secrets,re; s=pathlib.Path('.env.example').read_text(); open('.env','x').write(re.sub(r'(?m)^(JWT_SECRET|CSRF_SECRET|DB_PASSWORD|REDIS_PASSWORD)=$',lambda m:m.group(0)+secrets.token_hex(32),s))"
docker compose up -d --wait
make migration-up
make run
```

Use http://localhost:8081/healthz and http://localhost:8081/readyz.
The first checks the HTTP process. Readiness checks PostgreSQL and enabled
Redis within two seconds and returns 503 on failure. Both bypass rate limits.
Development Swagger UI is at http://localhost:8081/swagger/index.html
and uses Swagger 2.0. Run `make swagger` to regenerate it.

Run `docker compose stop` to stop the local services. Data persists in named
volumes. Changing DB_PASSWORD after initialization also requires changing
the database role password. Keep generated passwords URL-safe for Make.

### Configuration

See [.env.example](.env.example) for the complete variable list. Existing
environment variables take precedence. Never commit .env. Generate each
secret independently from at least 32 random bytes. JWT_SECRET and CSRF_SECRET
are mandatory even when CSRF is off. Rotating them invalidates existing tokens.

* Use APP_MODE=production outside development and configure DB_SSLMODE=verify-full
  with a trusted PostgreSQL certificate. The local example disables TLS.
  Use the same DB_SSLMODE for application and migrations.
* REDIS_ENABLED defaults to true. Set it to false to skip Redis initialization
  and caching and use per-process rate limits. With Redis enabled set REDIS_ADDR
  and credentials as needed. Compose requires REDIS_PASSWORD. Distributed
  rate limits require shared Redis. RATE_LIMIT_PERIOD uses Go duration syntax.
* CORS_ALLOW_ORIGINS accepts comma-separated exact origins including scheme
  and port. An empty list grants no cross-origin access. Credentials are off
  by default. HTTP_BODY_LIMIT is in bytes and defaults to 1 MiB.
* New passwords require at least eight characters with upper and lowercase
  letters and a digit, up to 72 bytes. Input strings are preserved. Escape
  untrusted text at the HTML rendering boundary.

### Migrations and checks

Use `make migration-create name=example`, `make migration-up` and
`make migration-down` (one step). Back up existing data first. Migration 3
rejects duplicate active emails (case-sensitive), blank required fields,
invalid email lengths and null timestamps. Correct conflicting rows before
retrying. Rolling back removes the constraints and active-email index.

Run `go vet ./...`, `go test -race -count=1 -cover ./...` (requires CGO and
a C compiler), `make mock` and `docker build -t onion .`. Set TEST_DATABASE_URL
to a disposable PostgreSQL URL with schema creation privileges to include
the concurrent signup and migration tests. Each run uses a temporary schema.
CI also checks formatting, dependency boundaries, golangci-lint and govulncheck.
Require the Foundation workflow's checks job in the main branch ruleset.
See [hardening notes](docs/hardening.md) for verification and release gates.

---

<a id="testing"></a>

## 🧪 Testing Philosophy: Modular, Parallel, and Readable

This boilerplate emphasizes a structured and efficient approach to testing, centered around the helpers found in `internal/testutil/test.go`. The goal is to make tests easy to write, read, and maintain, while also ensuring they run as quickly as possible.

### Core Principles

1.  **Table-Driven Tests**: We use the standard Go idiom of table-driven tests. The `testutil.RunStepCases` function provides a generic runner that iterates through a slice of test cases, reducing boilerplate.

2.  **Modular Test Cases (`TestStepCase`)**: Instead of a single, monolithic test function, each case is a `struct` (`TestStepCase`) with distinct fields for each phase of the test:
    *   `Name`: A descriptive name for the test case.
    *   `Setup`: An "Arrange" function to prepare mocks and dependencies. This is where you define expected calls and return values.
    *   `Exec`: An "Act" function that executes the code being tested (e.g., calling a use case method).
    *   `Assert` / `AssertWithDeps`: An assertion function to validate the outcome, check the error, or inspect the state of mocks after the execution.

    This structure enforces the **Arrange-Act-Assert** pattern, making each test's purpose clear and self-contained.

3.  **Parallel Execution (`t.Parallel()`)**:
    *   **Why?** To significantly speed up the test suite. Inside `testutil.RunStepCases`, each test case (`t.Run(...)`) is immediately marked for parallel execution with `t.Parallel()`. This allows Go's test runner to execute multiple test cases concurrently, which is especially beneficial as the number of tests grows.
    *   **Isolation**: Keep mutable state local to each case. The `newDeps(t)` function passed to `RunStepCases` ensures that every test case gets its own fresh set of dependencies (like mock repositories and use cases). Shared global state still needs separate care.

### Example Test Flow

The example below exercises the owner ID boundary without running Gin or PostgreSQL. The mock expects both the Todo ID and the caller ID. Leaving the owner out breaks the test.

```go
func TestTodoUsecase_HidesOtherOwners(t *testing.T) {
    type deps struct {
        repo *mocks.TodoRepository
    }

    cases := []testutil.TestStepCase[deps]{
        {
            Name: "another user's todo is hidden",
            Setup: func(d deps) {
                d.repo.On("FindByID", mock.Anything, int64(7), uint64(2)).
                    Return(nil, domain.ErrNotFound).Once()
            },
            Exec: func(ctx context.Context, d deps) error {
                uc := usecase.NewTodoUsecase(d.repo)
                _, err := uc.GetByID(ctx, 7, 2)
                return err
            },
            WantErr: domain.ErrNotFound,
        },
    }

    testutil.RunStepCases(t, cases, func(t *testing.T) deps {
        return deps{repo: mocks.NewTodoRepository(t)}
    })
}
```

The mock verifies that the use case passes the correct IDs. It cannot tell us whether PostgreSQL actually filters on both. The [PostgreSQL integration test](internal/repository/gorm/integration_test.go) tries to read, update and delete another user's Todo, then checks that the owner's data is intact. It also runs two concurrent signups and expects one success and one conflict.

---

## 🏁 Conclusion

This Go boilerplate is an opinionated but pragmatic implementation of Clean/Onion Architecture, tailored for the realities of developing small to medium-sized applications. It intentionally trades architectural purity for development velocity by adopting the "Dirty Onion" pattern, while simultaneously introducing robust safeguards like the strict DTO binding pipeline to maintain security and data integrity.

The goal is to provide a solid foundation that is easy to understand, extend, and maintain. By establishing clear patterns for dependency injection, configuration, testing, and request handling, it allows developers to focus on writing business logic rather than reinventing the wheel.

Thank you for taking the time to review this project. I hope it serves as a useful reference or starting point for your own Go applications. All feedback is welcome!

---

<a id="api"></a>

## 📚 API Documentation

Run `make swagger` to regenerate the Swagger 2.0 specification from Go comments. In development, open [Swagger UI](http://localhost:8081/swagger/index.html) to explore the API.

POST JSON containing email and password to `/api/v1/signup` then
`/api/v1/signin`. Send the returned `data.token` as
`Authorization: Bearer <token>`. JWT_TOKEN_EXPIRATION is in hours. Sign in
again after expiry. Authentication uses the Authorization header exclusively.

With CSRF_ENABLED=true, first GET `/csrf-token`, retain its cookie and send
`data.csrf_token` as X-CSRF-Token on unsafe methods, including signup and
signin. The cookie lifetime is 3600 seconds. Configure CSRF_TRUSTED_ORIGINS
for other browser origins, enable CORS credentials when needed and use
HTTPS. For local HTTP only, set CSRF_SECURE=false.

| Endpoint under /api/v1 | Methods | Access |
| --- | --- | --- |
| /todo | GET, POST | Signed-in user's collection |
| /todo/{id} | GET, PUT, DELETE | Owner |
| /user/{id} | GET, PUT, DELETE | Own account |
| /user | GET, POST | Development only, authenticated |
| /user/all | GET | Experimental unpaginated development example, authenticated |

The standalone AES and file response helpers are experimental examples
outside the application flow. Review them before use.
