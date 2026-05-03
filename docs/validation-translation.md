# Validation Translation Guide

## Konsep

Project ini menggunakan **translator dari validator library** untuk menghasilkan pesan error yang user-friendly. Tidak ada duplikasi logic manual untuk pesan error.

## Cara Kerja

### 1. Setup Validator dengan Translator

```go
// pkg/utils/validate.go
type Validator struct {
    Validate   *validator.Validate
    Translator ut.Translator  // ← Expose translator
}

func NewValidator() *Validator {
    val := validator.New()
    trans, _ := uni.GetTranslator("en")
    
    // Default translations sudah di-register
    _ = en_translations.RegisterDefaultTranslations(val, trans)
    
    // Custom validation + translation
    _ = val.RegisterValidation("password_secure", validatePasswordSecure)
    _ = val.RegisterTranslation("password_secure", trans, ...)
    
    return &Validator{
        Validate:   val,
        Translator: trans,  // ← Simpan translator
    }
}
```

### 2. Binder Menyimpan Translator

```go
// pkg/utils/binding.go
type Binder struct {
    validator  *validator.Validate
    translator ut.Translator  // ← Simpan translator
}

func (b *Binder) GetTranslator() ut.Translator {
    return b.translator  // ← Provide getter
}
```

### 3. Format Error Menggunakan fe.Translate()

```go
// pkg/utils/response.go
func FormatValidationError(err error, trans ut.Translator) []ValidationError {
    var ve validator.ValidationErrors
    if errors.As(err, &ve) {
        for i, fe := range ve {
            result[i] = ValidationError{
                Field:   fe.Field(),
                Tag:     fe.Tag(),
                Message: fe.Translate(trans),  // ← Gunakan built-in translate!
            }
        }
    }
    return result
}
```

### 4. Usage di Handler

```go
// internal/handler/http/user_handler.go
func (h *UserHandler) CreateUser(c *gin.Context) {
    var req request.CreateUserRequest
    
    if err := h.Binder.BindJSON(c, &req); err != nil {
        utils.ResponseValidationError(c, 
            utils.FormatBindingError(err, h.Binder.GetTranslator()))
        return
    }
}
```

## Menambahkan Custom Validation

### 1. Register Validation Logic

```go
// pkg/utils/validate.go
func NewValidator() *Validator {
    // ...
    
    // Register custom validation
    _ = val.RegisterValidation("custom_rule", validateCustomRule)
    
    // Register translation
    _ = val.RegisterTranslation("custom_rule", trans, 
        func(ut ut.Translator) error {
            return ut.Add("custom_rule", "{0} must meet custom requirement", true)
        }, 
        func(ut ut.Translator, fe validator.FieldError) string {
            t, _ := ut.T("custom_rule", fe.Field())
            return t
        })
    
    return &Validator{Validate: val, Translator: trans}
}

func validateCustomRule(fl validator.FieldLevel) bool {
    // Your validation logic here
    return true
}
```

### 2. Gunakan di Struct

```go
type CreateUserRequest struct {
    Username string `json:"username" validate:"required,custom_rule"`
}
```

## Keuntungan Pendekatan Ini

✅ **DRY (Don't Repeat Yourself)** - Tidak ada duplikasi logic pesan error  
✅ **Maintainable** - Semua translation di satu tempat  
✅ **Konsisten** - Mengikuti best practice validator library  
✅ **i18n Ready** - Mudah support multi-language di masa depan  
✅ **Type Safe** - Compiler akan mendeteksi jika ada yang salah  

## Migration dari Manual ke Translator

❌ **SEBELUM** (Manual):
```go
func getValidationMessage(fe validator.FieldError) string {
    switch fe.Tag() {
    case "required":
        return fmt.Sprintf("%s is required", fe.Field())
    case "email":
        return fmt.Sprintf("%s must be a valid email", fe.Field())
    // ... 50+ cases
    }
}
```

✅ **SESUDAH** (Translator):
```go
// Langsung gunakan built-in translation
message := fe.Translate(trans)
```

## Error Translation Flow

```
Request → Binding → Validation → Error?
                                   │
                                   ▼
                            validator.ValidationErrors
                                   │
                                   ▼
                            fe.Translate(trans)
                                   │
                                   ▼
                         User-Friendly Message
                                   │
                                   ▼
                            JSON Response
```

## Contoh Response

```json
{
  "status": 422,
  "message": "validation_error",
  "errors": [
    {
      "field": "email",
      "tag": "email",
      "message": "email must be a valid email address"
    },
    {
      "field": "password",
      "tag": "password_secure",
      "message": "password must contain at least one uppercase, one lowercase, and one number"
    }
  ]
}
```
