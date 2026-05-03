# Implementing Strict Binding in Go: A Defense-in-Depth Approach to Input Validation

When building APIs, one of the most critical aspects of security and data integrity is how we handle incoming data. In this blog post, I'll walk you through a **strict binding** pattern I've implemented in Go using the Gin framework—a multi-layered approach that combines strict field validation, data binding, sanitization, and validation into a cohesive pipeline.

## The Problem: Why Default Binding Isn't Enough

Most web frameworks, including Gin, provide built-in binding mechanisms that map incoming request data to Go structs. While convenient, these default bindings have several limitations:

1. **Unknown fields are silently ignored** - If a client sends extra fields, they're simply discarded without warning
2. **No protection against mass assignment attacks** - Malicious actors could attempt to inject unexpected fields
3. **Binding and validation are separate concerns** - You often need to manually chain these operations
4. **No built-in sanitization** - XSS prevention and data cleaning must be handled separately

## The Solution: Strict Binding Pipeline

I've implemented a strict binding pattern that enforces a **defense-in-depth** strategy with the following pipeline:

```
┌─────────────────────────────────────────────────────────────────────┐
│                      REQUEST PROCESSING PIPELINE                     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │
│   │   STRICT     │    │    DATA      │    │    INPUT     │          │
│   │   BINDING    │───▶│   BINDING    │───▶│  SANITIZE    │          │
│   │   CHECK      │    │              │    │              │          │
│   └──────────────┘    └──────────────┘    └──────────────┘          │
│          │                   │                   │                   │
│          ▼                   ▼                   ▼                   │
│   Reject unknown      Map request data    Clean & escape            │
│   fields early        to struct           all string fields         │
│                                                                      │
│                              │                                       │
│                              ▼                                       │
│                       ┌──────────────┐                              │
│                       │  VALIDATION  │                              │
│                       │              │                              │
│                       └──────────────┘                              │
│                              │                                       │
│                              ▼                                       │
│                       Validate all                                   │
│                       business rules                                 │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

Let's break down each component.

---

## Step 1: Strict Field Validation

The first line of defense is rejecting requests that contain unknown fields. This prevents mass assignment attacks and ensures clients only send expected data.

### Implementation

```go
var tagCache = sync.Map{}

func GetAllowedFields(obj interface{}, tagKey string) map[string]bool {
    t := reflect.TypeOf(obj)
    if t.Kind() == reflect.Ptr {
        t = t.Elem()
    }

    // Cache the allowed fields to avoid repeated reflection
    cacheKey := fmt.Sprintf("%s:%s", t.String(), tagKey)
    if val, ok := tagCache.Load(cacheKey); ok {
        return val.(map[string]bool)
    }

    allowed := make(map[string]bool)
    for i := 0; i < t.NumField(); i++ {
        tag := t.Field(i).Tag.Get(tagKey)
        if tag != "" {
            cleanTag := strings.Split(tag, ",")[0]
            allowed[cleanTag] = true
        }
    }
    tagCache.Store(cacheKey, allowed)
    return allowed
}
```

This function uses Go's reflection to extract all valid field names from struct tags. The results are cached using `sync.Map` to avoid the overhead of repeated reflection calls.

### Strict Body Binding (JSON)

```go
func StrictBodyBinding(c *gin.Context, obj interface{}) error {
    allowed := GetAllowedFields(obj, "json")
    body, err := c.GetRawData()
    if err != nil {
        return err
    }

    var data map[string]interface{}
    if err := json.Unmarshal(body, &data); err != nil {
        return err
    }

    for key := range data {
        if !allowed[key] {
            return errors.New("unknown_field_" + key)
        }
    }

    return nil
}
```

### Strict Query Binding

```go
func StrictQueryBinding(c *gin.Context, obj interface{}) error {
    allowed := GetAllowedFields(obj, "form")
    for key := range c.Request.URL.Query() {
        if !allowed[key] {
            return errors.New("unknown_field_" + key)
        }
    }

    return nil
}
```

### Strict Form Binding

```go
func StrictFormBinding(c *gin.Context, obj interface{}) error {
    allowed := GetAllowedFields(obj, "form")

    if err := c.Request.ParseForm(); err == nil {
        for key := range c.Request.PostForm {
            if !allowed[key] {
                return errors.New("unknown_field_" + key)
            }
        }
    }

    // Handle multipart form data
    if c.ContentType() == "multipart/form-data" {
        form, err := c.MultipartForm()
        if err == nil {
            for key := range form.Value {
                if !allowed[key] {
                    return errors.New("unknown_field_" + key)
                }
            }
            for key := range form.File {
                if !allowed[key] {
                    return errors.New("unknown_field_" + key)
                }
            }
        }
    }

    return nil
}
```

---

## Step 2: Data Binding

After verifying that all incoming fields are allowed, we proceed with the actual data binding using Gin's built-in methods:

```go
if err := c.ShouldBindJSON(obj); err != nil {
    return err
}
```

This step maps the JSON/form/query data to the Go struct, handling type conversions automatically.

---

## Step 3: Input Sanitization

Before validation, we sanitize all string fields to prevent XSS attacks and clean up user input:

```go
val := reflect.ValueOf(obj)
if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
    return errors.New("binding_target_must_be_struct_pointer")
}

helper.RecursiveSanitize(val.Elem())
```

The `RecursiveSanitize` function traverses the struct and sanitizes all string fields, including nested structs.

---

## Step 4: Validation

Finally, we validate the sanitized data against our business rules:

```go
if err := b.validator.Struct(obj); err != nil {
    return err
}
```

### Custom Validator Setup

```go
func NewValidator() *Validator {
    en := en.New()
    uni := ut.New(en, en)
    trans, _ := uni.GetTranslator("en")

    val := validator.New()

    // Register custom json tag name func for better error messages
    val.RegisterTagNameFunc(func(fld reflect.StructField) string {
        name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
        if name == "-" {
            return ""
        }
        return name
    })

    _ = en_translations.RegisterDefaultTranslations(val, trans)

    // Register custom validations
    _ = val.RegisterValidation("password_secure", validatePasswordSecure)

    return &Validator{Validate: val}
}
```

---

## The Complete Binder Interface

Here's how all components come together in the `Binder` struct:

```go
type Binder struct {
    validator *validator.Validate
}

func NewBinder(v *Validator) *Binder {
    return &Binder{
        validator: v.Validate,
    }
}

func (b *Binder) BindJSON(c *gin.Context, obj interface{}) error {
    // Step 1: Strict field check
    if err := StrictBodyBinding(c, obj); err != nil {
        return err
    }

    // Step 2: Bind data to struct
    if err := c.ShouldBindJSON(obj); err != nil {
        return err
    }

    // Step 3: Validate struct type
    val := reflect.ValueOf(obj)
    if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
        return errors.New("binding_target_must_be_struct_pointer")
    }

    // Step 4: Sanitize all string fields
    helper.RecursiveSanitize(val.Elem())

    // Step 5: Validate business rules
    if err := b.validator.Struct(obj); err != nil {
        return err
    }

    return nil
}
```

---

## Usage Example

### Define Your Request Struct

```go
package request

type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=2,max=100"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8,password_secure"`
}

type GetUsersRequest struct {
    Page    int    `form:"page" validate:"omitempty,min=1"`
    Limit   int    `form:"limit" validate:"omitempty,min=1,max=100"`
    Search  string `form:"search" validate:"omitempty,max=100"`
}
```

### Use in Handler

```go
package http

type UserHandler struct {
    usecase usecase.UserUseCaseInterface
    binder  *utils.Binder
}

func NewUserHandler(uc usecase.UserUseCaseInterface, binder *utils.Binder) *UserHandler {
    return &UserHandler{
        usecase: uc,
        binder:  binder,
    }
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var req request.CreateUserRequest

    if err := h.binder.BindJSON(c, &req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // req is now:
    // ✅ Strictly checked (no unknown fields)
    // ✅ Bound to struct
    // ✅ Sanitized (XSS prevention)
    // ✅ Validated (business rules)

    user, err := h.usecase.CreateUser(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUsers(c *gin.Context) {
    var req request.GetUsersRequest

    if err := h.binder.BindQuery(c, &req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    users, err := h.usecase.GetUsers(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, users)
}
```

---

## Why Perform Binding and Validation Separately?

You might wonder why we don't just use Gin's built-in validation. Here's the reasoning:

### The Dual Processing Trade-off

| Aspect | Our Approach | Default Gin Approach |
|--------|--------------|---------------------|
| **Unknown Field Detection** | ✅ Explicit rejection | ❌ Silently ignored |
| **Processing Steps** | 4 steps (strict → bind → sanitize → validate) | 1 step (bind with validate) |
| **Performance** | Slightly slower (2x JSON parsing) | Faster |
| **Security** | Defense-in-depth | Single layer |
| **Flexibility** | Full control over each step | Limited customization |

### Advantages

1. **Security First** - Unknown fields are rejected before any processing
2. **Clear Separation of Concerns** - Each step has a single responsibility
3. **Sanitization Between Bind and Validate** - Data is cleaned before validation
4. **Custom Error Messages** - Better control over error responses
5. **Protection Against Mass Assignment** - Prevents injection of unexpected fields
6. **Audit Trail** - Easier to log and debug each processing step

### Disadvantages

1. **Performance Overhead** - JSON is parsed twice (once for field check, once for binding)
2. **Code Complexity** - More code to maintain
3. **Reflection Usage** - Reflection has runtime overhead (mitigated by caching)
4. **Memory Usage** - Temporary map allocation for field checking

### Performance Considerations

The double JSON parsing is a deliberate trade-off. We mitigate this through:

1. **Tag Caching** - `sync.Map` stores allowed fields to avoid repeated reflection
2. **Early Failure** - Invalid requests fail fast at the first step
3. **Lazy Evaluation** - Expensive operations only run if previous checks pass

```go
var tagCache = sync.Map{}

// Cached lookup - O(1) after first call
if val, ok := tagCache.Load(cacheKey); ok {
    return val.(map[string]bool)
}
```

---

## When to Use This Pattern

### Use Strict Binding When:

- Building APIs that handle sensitive data
- Security is a priority over raw performance
- You need protection against mass assignment attacks
- You want clear, predictable error messages
- You're building public-facing APIs

### Consider Alternatives When:

- Building internal microservices with trusted clients
- Performance is critical and input is already validated upstream
- Working with extremely large payloads
- Simple CRUD operations with minimal security requirements

---

## Conclusion

Strict binding is a powerful pattern for building secure Go APIs. While it introduces some performance overhead, the security benefits often outweigh the costs. By implementing a clear pipeline of **strict checking → binding → sanitization → validation**, we create a robust defense-in-depth strategy that:

1. Rejects unknown fields early
2. Maps data safely to structs
3. Cleans potentially dangerous input
4. Validates business rules

This approach gives us confidence that by the time data reaches our business logic, it's been thoroughly vetted and sanitized.

The key is understanding the trade-offs and choosing the right level of strictness for your application's requirements. For most production APIs handling user data, the extra safety is well worth the minimal performance cost.

---

## Further Reading

- [Gin Web Framework Documentation](https://gin-gonic.com/docs/)
- [go-playground/validator Documentation](https://github.com/go-playground/validator)
- [OWASP Mass Assignment Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Mass_Assignment_Cheat_Sheet.html)
- [Defense in Depth Security Strategy](https://en.wikipedia.org/wiki/Defense_in_depth_(computing))

---

*This blog post documents a strict binding implementation pattern used in production Go APIs. The code examples are simplified for clarity but represent real-world usage patterns.*
