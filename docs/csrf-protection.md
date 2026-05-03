# CSRF Protection Implementation Guide

## Table of Contents

1. [Apa itu CSRF?](#apa-itu-csrf)
2. [Arsitektur CSRF Protection](#arsitektur-csrf-protection)
3. [Implementasi Middleware](#implementasi-middleware)
4. [Flow Validasi CSRF](#flow-validasi-csrf)
5. [Swagger Integration](#swagger-integration)
6. [Frontend Integration](#frontend-integration)
7. [Best Practices](#best-practices)
8. [Troubleshooting](#troubleshooting)

---

## Apa itu CSRF?

**Cross-Site Request Forgery (CSRF)** adalah serangan yang memaksa user yang sudah terautentikasi untuk menjalankan aksi yang tidak diinginkan pada aplikasi web.

### Contoh Serangan CSRF

```
┌─────────────────────────────────────────────────────────────┐
│                    CSRF ATTACK FLOW                          │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  1. User login ke bank.com                                   │
│     └─ Browser menyimpan session cookie                     │
│                                                              │
│  2. User mengunjungi evil.com (tanpa logout dari bank)       │
│                                                              │
│  3. evil.com memiliki hidden form:                           │
│     <form action="https://bank.com/transfer" method="POST"> │
│       <input name="to" value="hacker_account"/>             │
│       <input name="amount" value="1000000"/>                │
│     </form>                                                  │
│     <script>document.forms[0].submit();</script>            │
│                                                              │
│  4. Browser OTOMATIS mengirim cookie bank.com!              │
│     └─ Transfer berhasil tanpa sepengetahuan user ❌         │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Solusi: Double Submit Cookie Pattern

```
┌─────────────────────────────────────────────────────────────┐
│               CSRF PROTECTION FLOW                           │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  1. Server generate token dan kirim sebagai:                 │
│     ├─ Cookie: _csrf=encrypted_token (HttpOnly)             │
│     └─ Header: X-CSRF-Token=plain_token                     │
│                                                              │
│  2. Client menyimpan plain_token                             │
│                                                              │
│  3. Untuk setiap unsafe request, client kirim:               │
│     ├─ Cookie: _csrf=encrypted_token (auto by browser)      │
│     └─ Header: X-CSRF-Token=plain_token (manual)            │
│                                                              │
│  4. Server validasi:                                         │
│     ├─ Decrypt cookie                                        │
│     ├─ Compare dengan header                                 │
│     └─ Match? ✅ Allow : ❌ Reject                            │
│                                                              │
│  5. evil.com TIDAK BISA:                                     │
│     ├─ ❌ Membaca cookie (HttpOnly + SameSite)               │
│     ├─ ❌ Membaca response header (CORS)                     │
│     └─ ❌ Mengirim header X-CSRF-Token yang valid            │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## Arsitektur CSRF Protection

### File Structure

```
internal/handler/
├── middleware/
│   └── csrf.go          # CSRF middleware implementation
├── http/
│   └── csrf_handler.go  # CSRF token endpoint (optional)
└── routes/
    └── routes.go        # Route configuration
```

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                    CSRF COMPONENTS                           │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌─────────────────┐    ┌─────────────────┐                 │
│  │  CSRFMiddleware │───▶│ gorilla/csrf    │                 │
│  │                 │    │ csrf.Protect()  │                 │
│  └────────┬────────┘    └─────────────────┘                 │
│           │                                                  │
│           ▼                                                  │
│  ┌─────────────────┐    ┌─────────────────┐                 │
│  │ csrfErrorHandler│    │ CSRFTokenHandler│                 │
│  │ (403 response)  │    │ (get token API) │                 │
│  └─────────────────┘    └─────────────────┘                 │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## Implementasi Middleware

### csrf.go

```go
package middleware

import (
    "context"
    "go-onion-boilerplate/config"
    "go-onion-boilerplate/pkg/utils"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/csrf"
)

// csrfContextKey is the key used to store gin context in request context
type csrfContextKey struct{}

// CSRFMiddleware creates a CSRF protection middleware using gorilla/csrf
func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc {
    // Build CSRF options ONCE (outside the handler for performance)
    opts := []csrf.Option{
        csrf.Path("/"),
        csrf.MaxAge(3600 * 12), // 12 hours
        csrf.HttpOnly(true),
        csrf.SameSite(csrf.SameSiteLaxMode),
        csrf.Secure(cfg.CSRFSecure),
        csrf.RequestHeader("X-CSRF-Token"),
        csrf.FieldName("csrf_token"),
        csrf.CookieName("_csrf"),
        csrf.ErrorHandler(http.HandlerFunc(csrfErrorHandler)),
    }

    // Create CSRF protection handler ONCE
    csrfHandler := csrf.Protect([]byte(cfg.CSRFSecret), opts...)

    return func(c *gin.Context) {
        // Store gin context in request context for error handler access
        ctx := context.WithValue(c.Request.Context(), csrfContextKey{}, c)
        c.Request = c.Request.WithContext(ctx)

        // Wrap gin handler with gorilla/csrf
        csrfHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Set CSRF token in context for templates/responses
            token := csrf.Token(r)
            c.Set("csrf_token", token)

            // Set CSRF token in response header for SPA/API clients
            c.Header("X-CSRF-Token", token)

            c.Next()
        })).ServeHTTP(c.Writer, c.Request)
    }
}

// csrfErrorHandler handles CSRF validation errors
func csrfErrorHandler(w http.ResponseWriter, r *http.Request) {
    // Retrieve gin context from request context
    if c, ok := r.Context().Value(csrfContextKey{}).(*gin.Context); ok {
        utils.ResponseForbidden(c, "CSRF token invalid or missing")
        return
    }

    // Fallback if gin context not found (shouldn't happen)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusForbidden)
    w.Write([]byte(`{"status":403,"message":"CSRF token invalid or missing"}`))
}

// GetCSRFToken is a helper to get the CSRF token from gin context
func GetCSRFToken(c *gin.Context) string {
    token, exists := c.Get("csrf_token")
    if !exists {
        return ""
    }
    return token.(string)
}

// CSRFTokenHandler returns a handler that provides the CSRF token
// Useful for SPA applications to get the initial CSRF token
func CSRFTokenHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := GetCSRFToken(c)
        c.JSON(http.StatusOK, gin.H{
            "csrf_token": token,
        })
    }
}
```

### Performance Optimization

```
┌─────────────────────────────────────────────────────────────┐
│                 PERFORMANCE COMPARISON                       │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ❌ SLOW (options inside handler):                           │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc { │ │
│  │     return func(c *gin.Context) {                      │ │
│  │         opts := []csrf.Option{...}  // ❌ Every request │ │
│  │         csrfHandler := csrf.Protect(...)  // ❌ Heavy!  │ │
│  │         csrfHandler(...).ServeHTTP(...)                │ │
│  │     }                                                   │ │
│  │ }                                                       │ │
│  └────────────────────────────────────────────────────────┘ │
│  Time per request: ~6.1µs                                    │
│                                                              │
│  ✅ FAST (options outside handler):                          │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc { │ │
│  │     opts := []csrf.Option{...}      // ✅ Once at init  │ │
│  │     csrfHandler := csrf.Protect(...) // ✅ Cached       │ │
│  │                                                         │ │
│  │     return func(c *gin.Context) {                      │ │
│  │         ctx := context.WithValue(...)  // Lightweight   │ │
│  │         csrfHandler(...).ServeHTTP(...)                │ │
│  │     }                                                   │ │
│  │ }                                                       │ │
│  └────────────────────────────────────────────────────────┘ │
│  Time per request: ~1.15µs                                   │
│                                                              │
│  IMPROVEMENT: ~5x faster! 🚀                                 │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Context Key Pattern

Untuk mengakses `gin.Context` di error handler (yang hanya menerima `http.ResponseWriter` dan `*http.Request`), kita menggunakan **Context Key Pattern**:

```go
// 1. Define context key
type csrfContextKey struct{}

// 2. Store gin context in request context
ctx := context.WithValue(c.Request.Context(), csrfContextKey{}, c)
c.Request = c.Request.WithContext(ctx)

// 3. Retrieve in error handler
if c, ok := r.Context().Value(csrfContextKey{}).(*gin.Context); ok {
    utils.ResponseForbidden(c, "CSRF token invalid or missing")
}
```

---

## Flow Validasi CSRF

### Gorilla CSRF Internal Validation

```
┌─────────────────────────────────────────────────────────────┐
│              GORILLA CSRF VALIDATION FLOW                    │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Request Masuk                                               │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────┐                │
│  │ 1. Cek HTTP Method                       │                │
│  │    ├─ Safe (GET, HEAD, OPTIONS, TRACE)  │                │
│  │    │  └─ SKIP validation, generate token │                │
│  │    └─ Unsafe (POST, PUT, PATCH, DELETE) │                │
│  │       └─ PROCEED to validation           │                │
│  └─────────────────────────────────────────┘                │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────┐                │
│  │ 2. Ambil CSRF Cookie dari Request       │                │
│  │    Cookie Name: "_csrf"                 │                │
│  └─────────────────────────────────────────┘                │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────┐                │
│  │ 3. Ambil CSRF Token dari:               │                │
│  │    - Header: X-CSRF-Token               │                │
│  │    - Form Field: csrf_token             │                │
│  └─────────────────────────────────────────┘                │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────┐                │
│  │ 4. Decrypt Cookie dengan AuthKey        │                │
│  │    (32-byte key untuk HMAC)             │                │
│  └─────────────────────────────────────────┘                │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────┐                │
│  │ 5. Compare Token dengan Cookie          │                │
│  │    - Token harus match dengan cookie    │                │
│  │    - Gunakan constant-time comparison   │                │
│  └─────────────────────────────────────────┘                │
│       │                                                      │
│       ▼                                                      │
│  Valid? ──Yes──▶ Continue to Handler                        │
│     │                                                        │
│    No                                                        │
│     │                                                        │
│     ▼                                                        │
│  Call ErrorHandler (403 Forbidden)                          │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Request Scenarios

#### Scenario 1: New Client (No Cookie)

```
REQUEST: GET /csrf-token
Headers: (none)
Cookie: (none)

┌─────────────────────────────────────────────────────────┐
│ CSRFMiddleware                                          │
│ ├─ Method: GET (safe) → Skip validation                │
│ ├─ Cookie: none → Generate new token!                  │
│ │   └─ newToken = "abc123xyz"                          │
│ ├─ Set-Cookie: _csrf=encrypted_abc123xyz (auto)        │
│ ├─ c.Set("csrf_token", "abc123xyz")                    │
│ └─ c.Header("X-CSRF-Token", "abc123xyz")               │
└─────────────────────────────────────────────────────────┘

RESPONSE:
Status: 200
Headers:
  X-CSRF-Token: abc123xyz
  Set-Cookie: _csrf=encrypted_abc123xyz; HttpOnly; Secure; SameSite=Lax
Body:
  {"csrf_token": "abc123xyz"}
```

#### Scenario 2: Valid Token

```
REQUEST: POST /api/v1/user
Headers:
  X-CSRF-Token: abc123xyz
Cookie:
  _csrf=encrypted_abc123xyz

┌─────────────────────────────────────────────────────────┐
│ CSRFMiddleware                                          │
│ ├─ Method: POST (unsafe) → Validate!                   │
│ │   ├─ Decrypt cookie → "abc123xyz"                    │
│ │   ├─ Compare with header → "abc123xyz"               │
│ │   └─ MATCH! ✅ Continue                               │
│ ├─ c.Set("csrf_token", "abc123xyz")                    │
│ └─ c.Header("X-CSRF-Token", "abc123xyz")               │
└─────────────────────────────────────────────────────────┘

RESPONSE:
Status: 201
Headers:
  X-CSRF-Token: abc123xyz (can reuse!)
```

#### Scenario 3: Invalid Token

```
REQUEST: POST /api/v1/user
Headers:
  X-CSRF-Token: wrong_token_xyz
Cookie:
  _csrf=encrypted_abc123xyz

┌─────────────────────────────────────────────────────────┐
│ CSRFMiddleware                                          │
│ ├─ Method: POST (unsafe) → Validate!                   │
│ │   ├─ Decrypt cookie → "abc123xyz"                    │
│ │   ├─ Compare with header → "wrong_token_xyz"         │
│ │   └─ NOT MATCH! ❌                                    │
│ └─ csrfErrorHandler() → 403 Forbidden                  │
│    └─ Handler NOT executed!                            │
└─────────────────────────────────────────────────────────┘

RESPONSE:
Status: 403
Body:
  {"status": 403, "message": "CSRF token invalid or missing"}
```

#### Scenario 4: Missing Token

```
REQUEST: POST /api/v1/user
Headers: (no X-CSRF-Token)
Cookie:
  _csrf=encrypted_abc123xyz

┌─────────────────────────────────────────────────────────┐
│ CSRFMiddleware                                          │
│ ├─ Method: POST (unsafe) → Validate!                   │
│ │   ├─ Cookie exists → "abc123xyz"                     │
│ │   ├─ Header: nil                                     │
│ │   └─ TOKEN MISSING! ❌                                │
│ └─ csrfErrorHandler() → 403 Forbidden                  │
└─────────────────────────────────────────────────────────┘

RESPONSE:
Status: 403
Body:
  {"status": 403, "message": "CSRF token invalid or missing"}
```

---

## Swagger Integration

### Security Definitions

Tambahkan security definitions di routes.go:

```go
// @title           Go Onion Boilerplate
// @version         1.0
// @description     API for Go Onion Boilerplate project
// @termsOfService  http://swagger.io/terms/
// @host            127.0.0.1:8081

// @securityDefinitions.apikey JwtToken
// @in header
// @name Authorization
// @description JWT Authorization header using the Bearer scheme. Example: "Bearer {token}"

// @securityDefinitions.apikey CsrfToken
// @in header
// @name X-CSRF-Token
// @description CSRF token for form submissions. Get token from GET /csrf-token

// @BasePath        /
func SetupRoutes(deps *Dependencies) *gin.Engine {
    // ...
}
```

### CSRF Token Endpoint with Swagger Docs

```go
// csrf_handler.go
package http

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type CSRFHandler struct{}

func NewCSRFHandler(r *gin.RouterGroup) {
    handler := &CSRFHandler{}
    
    r.GET("/csrf-token", handler.GetToken)
}

// GetToken godoc
// @Summary      Get CSRF token
// @Description  Get CSRF token for form submissions. Token is also returned in X-CSRF-Token response header.
// @Tags         security
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string{csrf_token=string}  "CSRF token"
// @Router       /csrf-token [get]
func (h *CSRFHandler) GetToken(c *gin.Context) {
    token, _ := c.Get("csrf_token")
    c.JSON(http.StatusOK, gin.H{
        "csrf_token": token,
    })
}
```

### Endpoint dengan CSRF Protection

```go
// CreateUser godoc
// @Summary      Create new user
// @Description  Create a new user with CSRF protection
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      request.CreateUserRequest  true  "User data"
// @Success      201  {object}  utils.SuccessResponse{data=domain.User}
// @Failure      400  {object}  utils.ErrorResponse
// @Failure      403  {object}  utils.ErrorResponse  "CSRF token invalid or missing"
// @Failure      422  {object}  utils.ValidationErrorResponse
// @Failure      500  {object}  utils.ErrorResponse
// @Security     CsrfToken
// @Router       /api/v1/user [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
    // ...
}
```

### Endpoint dengan JWT + CSRF (Protected)

```go
// UpdateUser godoc
// @Summary      Update user
// @Description  Update user data (requires authentication and CSRF token)
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true   "User ID"
// @Param        request  body      request.UpdateUserRequest  true   "User data"
// @Success      200  {object}  utils.SuccessResponse{data=domain.User}
// @Failure      400  {object}  utils.ErrorResponse
// @Failure      401  {object}  utils.ErrorResponse  "Unauthorized"
// @Failure      403  {object}  utils.ErrorResponse  "CSRF token invalid or missing"
// @Failure      422  {object}  utils.ValidationErrorResponse
// @Failure      500  {object}  utils.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/user/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
    // ...
}
```

### Regenerate Swagger Docs

```bash
swag init -g internal/handler/routes/routes.go -o docs
```

### Swagger UI Result

Setelah regenerate, Swagger UI akan menampilkan:

1. **Authorize Button** dengan 2 options:
   - 🔒 **JwtToken** - Input: `Bearer <your-jwt-token>`
   - 🔒 **CsrfToken** - Input: `<your-csrf-token>`

2. **Security Requirements** di setiap endpoint:
   - Public endpoints: No lock icon
   - CSRF only: 🔒 CsrfToken
   - JWT only: 🔒 JwtToken
   - Both: 🔒 JwtToken + 🔒 CsrfToken

---

## Frontend Integration

### JavaScript/TypeScript API Client

```typescript
class ApiClient {
    private csrfToken: string | null = null;
    private baseUrl: string;
    
    constructor(baseUrl: string = '') {
        this.baseUrl = baseUrl;
    }
    
    // Initialize CSRF token (call once on app load)
    async init(): Promise<void> {
        try {
            const res = await fetch(`${this.baseUrl}/csrf-token`, {
                credentials: 'include', // IMPORTANT: send cookies
            });
            const data = await res.json();
            this.csrfToken = data.csrf_token;
        } catch (err) {
            console.error('Failed to get CSRF token:', err);
        }
    }
    
    async request<T>(
        url: string, 
        options: RequestInit = {}
    ): Promise<T> {
        // Get token if not exists
        if (!this.csrfToken) {
            await this.init();
        }
        
        const res = await fetch(`${this.baseUrl}${url}`, {
            ...options,
            headers: {
                'Content-Type': 'application/json',
                ...options.headers,
                ...(this.csrfToken && { 'X-CSRF-Token': this.csrfToken }),
            },
            credentials: 'include', // IMPORTANT: send cookies
        });
        
        // Update token from response header (rotation support)
        const newToken = res.headers.get('X-CSRF-Token');
        if (newToken) {
            this.csrfToken = newToken;
        }
        
        // Handle CSRF error
        if (res.status === 403) {
            const error = await res.json();
            if (error.message?.includes('CSRF')) {
                // Refresh token and retry
                await this.init();
                return this.request(url, options);
            }
            throw new Error(error.message);
        }
        
        if (!res.ok) {
            const error = await res.json();
            throw new Error(error.message);
        }
        
        return res.json();
    }
    
    // Convenience methods
    async get<T>(url: string): Promise<T> {
        return this.request(url, { method: 'GET' });
    }
    
    async post<T>(url: string, data: unknown): Promise<T> {
        return this.request(url, {
            method: 'POST',
            body: JSON.stringify(data),
        });
    }
    
    async put<T>(url: string, data: unknown): Promise<T> {
        return this.request(url, {
            method: 'PUT',
            body: JSON.stringify(data),
        });
    }
    
    async delete<T>(url: string): Promise<T> {
        return this.request(url, { method: 'DELETE' });
    }
}

// Usage
const api = new ApiClient('http://localhost:8081');

// Initialize once on app load
await api.init();

// Use for all requests
const users = await api.get('/api/v1/user');
const newUser = await api.post('/api/v1/user', { name: 'John' });
await api.put('/api/v1/user/1', { name: 'Jane' });
await api.delete('/api/v1/user/1');
```

### React Hook Example

```typescript
// useApi.ts
import { useCallback, useEffect, useRef } from 'react';

export function useApi() {
    const csrfToken = useRef<string | null>(null);
    
    useEffect(() => {
        // Get CSRF token on mount
        fetch('/csrf-token', { credentials: 'include' })
            .then(res => res.json())
            .then(data => {
                csrfToken.current = data.csrf_token;
            });
    }, []);
    
    const request = useCallback(async (url: string, options: RequestInit = {}) => {
        const res = await fetch(url, {
            ...options,
            headers: {
                'Content-Type': 'application/json',
                ...options.headers,
                ...(csrfToken.current && { 'X-CSRF-Token': csrfToken.current }),
            },
            credentials: 'include',
        });
        
        // Update token
        const newToken = res.headers.get('X-CSRF-Token');
        if (newToken) {
            csrfToken.current = newToken;
        }
        
        return res;
    }, []);
    
    return { request };
}

// Usage in component
function CreateUserForm() {
    const { request } = useApi();
    
    const handleSubmit = async (data: CreateUserData) => {
        const res = await request('/api/v1/user', {
            method: 'POST',
            body: JSON.stringify(data),
        });
        
        if (res.ok) {
            // Success
        }
    };
    
    return <form onSubmit={handleSubmit}>...</form>;
}
```

### Axios Interceptor

```typescript
import axios from 'axios';

const api = axios.create({
    baseURL: 'http://localhost:8081',
    withCredentials: true, // IMPORTANT: send cookies
});

// Store CSRF token
let csrfToken: string | null = null;

// Get initial token
api.get('/csrf-token').then(res => {
    csrfToken = res.data.csrf_token;
});

// Add token to requests
api.interceptors.request.use(config => {
    if (csrfToken) {
        config.headers['X-CSRF-Token'] = csrfToken;
    }
    return config;
});

// Update token from responses
api.interceptors.response.use(
    response => {
        const token = response.headers['x-csrf-token'];
        if (token) {
            csrfToken = token;
        }
        return response;
    },
    async error => {
        // Handle CSRF error
        if (error.response?.status === 403) {
            const message = error.response?.data?.message;
            if (message?.includes('CSRF')) {
                // Refresh token
                const res = await api.get('/csrf-token');
                csrfToken = res.data.csrf_token;
                
                // Retry original request
                error.config.headers['X-CSRF-Token'] = csrfToken;
                return api.request(error.config);
            }
        }
        return Promise.reject(error);
    }
);

export default api;
```

---

## Best Practices

### 1. Token Lifetime

```go
// ✅ Recommended: Long enough for user session
csrf.MaxAge(3600 * 12) // 12 hours

// ❌ Too short: User frustration
csrf.MaxAge(60) // 1 minute - too aggressive!

// ❌ Too long: Security risk
csrf.MaxAge(3600 * 24 * 30) // 30 days - too long!
```

### 2. Cookie Settings

```go
opts := []csrf.Option{
    // ✅ HttpOnly: Prevent JavaScript access to cookie
    csrf.HttpOnly(true),
    
    // ✅ Secure: Only send over HTTPS (production)
    csrf.Secure(cfg.CSRFSecure), // true in production
    
    // ✅ SameSite: Prevent cross-origin requests
    csrf.SameSite(csrf.SameSiteLaxMode), // or SameSiteStrictMode
    
    // ✅ Path: Apply to all routes
    csrf.Path("/"),
}
```

### 3. Secret Key Management

```go
// ✅ Use environment variable
csrfHandler := csrf.Protect([]byte(os.Getenv("CSRF_SECRET")), opts...)

// ✅ Minimum 32 bytes
// Generate: openssl rand -base64 32

// ❌ Never hardcode
csrfHandler := csrf.Protect([]byte("my-secret-key"), opts...) // BAD!
```

### 4. Error Handling

```go
// ✅ Consistent error format
func csrfErrorHandler(w http.ResponseWriter, r *http.Request) {
    if c, ok := r.Context().Value(csrfContextKey{}).(*gin.Context); ok {
        utils.ResponseForbidden(c, "CSRF token invalid or missing")
        return
    }
    // Fallback...
}

// ❌ Generic error (doesn't help debugging)
http.Error(w, "Forbidden", 403)
```

### 5. Frontend Token Management

```typescript
// ✅ Get token once on app init
await api.init();

// ✅ Reuse token for all requests
await api.post('/api/v1/user', data);
await api.put('/api/v1/user/1', data);

// ✅ Auto-refresh on 403
if (res.status === 403 && error.includes('CSRF')) {
    await api.init();
    // Retry...
}

// ❌ Don't get token before every request
async function createUser(data) {
    await api.init(); // BAD: unnecessary network call
    return api.post('/api/v1/user', data);
}
```

---

## Troubleshooting

### Common Issues

#### 1. "CSRF token invalid or missing"

**Causes:**
- Token not sent in header
- Token expired
- Cookie not sent (missing credentials)

**Solutions:**
```typescript
// Ensure credentials are sent
fetch(url, {
    credentials: 'include', // ← IMPORTANT!
    headers: {
        'X-CSRF-Token': csrfToken, // ← IMPORTANT!
    }
});
```

#### 2. Cookie Not Set

**Causes:**
- CORS blocking Set-Cookie
- SameSite=Strict with cross-origin

**Solutions:**
```go
// Backend CORS config
func CORSMiddleware() gin.HandlerFunc {
    return cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000"},
        AllowCredentials: true, // ← IMPORTANT!
        AllowHeaders:     []string{"X-CSRF-Token", "Content-Type"},
        ExposeHeaders:    []string{"X-CSRF-Token"}, // ← IMPORTANT!
    })
}
```

#### 3. Token Mismatch After Deploy

**Cause:**
- CSRF secret changed between deployments

**Solution:**
- Store secret in environment variable
- Use same secret across all instances
- Consider using external secret management (Vault, AWS Secrets Manager)

#### 4. Token Not Refreshing

**Cause:**
- Not reading X-CSRF-Token from response header

**Solution:**
```typescript
// Update token from every response
const newToken = res.headers.get('X-CSRF-Token');
if (newToken) {
    this.csrfToken = newToken;
}
```

### Debug Checklist

```
□ CSRF middleware enabled in routes?
□ Cookie being set? (Check browser DevTools → Application → Cookies)
□ Token being sent in header? (Check Network tab)
□ credentials: 'include' set in fetch?
□ CORS configured correctly?
□ Secret key same across instances?
□ Token not expired?
```

---

## Configuration Reference

### config.yaml

```yaml
http:
  csrf_enabled: true
  csrf_secret: "your-32-byte-secret-key-here-min"  # min 32 chars
  csrf_secure: true  # false for development (HTTP)
```

### Environment Variables

```bash
# .env
CSRF_ENABLED=true
CSRF_SECRET=your-32-byte-secret-key-here-min
CSRF_SECURE=true
```

### Config Struct

```go
type HTTP struct {
    // ... other fields
    CSRFEnabled bool   `mapstructure:"csrf_enabled"`
    CSRFSecret  string `mapstructure:"csrf_secret"`
    CSRFSecure  bool   `mapstructure:"csrf_secure"`
}
```

---

## Summary

| Aspect | Implementation |
|--------|----------------|
| **Library** | gorilla/csrf |
| **Pattern** | Double Submit Cookie |
| **Cookie** | `_csrf` (HttpOnly, Secure, SameSite=Lax) |
| **Header** | `X-CSRF-Token` |
| **Form Field** | `csrf_token` |
| **Validated Methods** | POST, PUT, PATCH, DELETE |
| **Skipped Methods** | GET, HEAD, OPTIONS, TRACE |
| **Token Lifetime** | 12 hours (configurable) |
| **Error Response** | 403 Forbidden |

---

*Last updated: January 2026*
