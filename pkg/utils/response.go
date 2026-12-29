package utils

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"

	"go-onion-boilerplate/pkg/utils/constant"
)

type MetaData struct {
	CurrentPage int64 `json:"current_page"`
	PerPage     int64 `json:"per_page"`
	TotalPages  int64 `json:"total_pages"`
	TotalCount  int64 `json:"total_count"`
}

// Response is the base response structure (for internal use)
type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
	Meta    *MetaData   `json:"meta,omitempty"`
}

type ValidationError struct {
	Field   string      `json:"field"`
	Tag     string      `json:"tag"`
	Value   interface{} `json:"value,omitempty"`
	Message string      `json:"message"`
}

type BindingError struct {
	Type    string      `json:"type"`
	Field   string      `json:"field,omitempty"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// getDefaultMessage returns default error message based on status code
func getDefaultMessage(message string, defaultErr error) string {
	if message == "" {
		return defaultErr.Error()
	}
	return message
}

func sendResponse(c *gin.Context, statusCode int, message string, data interface{}, errors interface{}, meta *MetaData) {
	if statusCode >= 400 {
		message = sanitizeClientErrorString(message)
		errors = sanitizeClientErrors(errors)
	}

	response := Response{
		Status:  statusCode,
		Message: message,
		Data:    data,
		Errors:  errors,
		Meta:    meta,
	}

	c.JSON(statusCode, response)
}

func sanitizeClientErrors(v interface{}) interface{} {
	switch t := v.(type) {
	case nil:
		return nil
	case error:
		return sanitizeClientErrorString(t.Error())
	case string:
		return sanitizeClientErrorString(t)
	case []string:
		out := make([]string, len(t))
		for i := range t {
			out[i] = sanitizeClientErrorString(t[i])
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		for i := range t {
			out[i] = sanitizeClientErrors(t[i])
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(t))
		for k, val := range t {
			out[k] = sanitizeClientErrorString(val)
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			out[k] = sanitizeClientErrors(val)
		}
		return out
	default:
		return v
	}
}

func sanitizeClientErrorString(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}

	lower := strings.ToLower(s)

	if strings.Contains(lower, "failed to connect to") ||
		strings.Contains(lower, "dial tcp") ||
		strings.Contains(lower, "connectex") ||
		strings.Contains(lower, "connection refused") ||
		strings.Contains(lower, "no such host") ||
		strings.Contains(lower, "server closed the connection") ||
		strings.Contains(lower, "i/o timeout") ||
		strings.Contains(lower, "sql: database is closed") ||
		strings.Contains(lower, "password authentication failed") {
		return "database unavailable"
	}

	return s
}

// Success Responses
func ResponseSuccess(c *gin.Context, data interface{}) {
	sendResponse(c, http.StatusOK, "success", data, nil, nil)
}

func ResponseSuccessWithMessage(c *gin.Context, message string, data interface{}) {
	sendResponse(c, http.StatusOK, message, data, nil, nil)
}

func ResponseCreated(c *gin.Context, data interface{}) {
	sendResponse(c, http.StatusCreated, "created", data, nil, nil)
}

func ResponseCreatedWithMessage(c *gin.Context, message string, data interface{}) {
	sendResponse(c, http.StatusCreated, message, data, nil, nil)
}

func ResponseNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func ResponsePagination(c *gin.Context, data interface{}, meta *MetaData) {
	sendResponse(c, http.StatusOK, "success", data, nil, meta)
}

// Error Responses
func ResponseBadRequest(c *gin.Context, message string, errors interface{}) {
	message = getDefaultMessage(message, constant.ErrBadRequest)
	sendResponse(c, http.StatusBadRequest, message, nil, errors, nil)
}

func ResponseUnauthorized(c *gin.Context, message string) {
	message = getDefaultMessage(message, constant.ErrUnauthorized)
	sendResponse(c, http.StatusUnauthorized, message, nil, nil, nil)
	c.Abort()
}

func ResponseForbidden(c *gin.Context, message string) {
	message = getDefaultMessage(message, constant.ErrForbidden)
	sendResponse(c, http.StatusForbidden, message, nil, nil, nil)
	c.Abort()
}

func ResponseNotFound(c *gin.Context, message string) {
	message = getDefaultMessage(message, constant.ErrNotFound)
	sendResponse(c, http.StatusNotFound, message, nil, nil, nil)
}

func ResponseConflict(c *gin.Context, message string, errors interface{}) {
	message = getDefaultMessage(message, constant.ErrConflict)
	sendResponse(c, http.StatusConflict, message, nil, errors, nil)
}

func ResponseValidationError(c *gin.Context, errors interface{}) {
	sendResponse(c, http.StatusUnprocessableEntity, "validation_error", nil, errors, nil)
}

func ResponseInternalServerError(c *gin.Context, message string) {
	message = getDefaultMessage(message, constant.ErrInternalServerError)
	sendResponse(c, http.StatusInternalServerError, message, nil, nil, nil)
}

func ResponseCustomError(c *gin.Context, statusCode int, message string, errors interface{}) {
	sendResponse(c, statusCode, message, nil, errors, nil)
}

func ResponseError(c *gin.Context, statusCode int, message string, errors interface{}) {
	sendResponse(c, statusCode, message, nil, errors, nil)
}

func ResponseMethodNotAllowed(c *gin.Context, message string) {
	message = getDefaultMessage(message, constant.ErrMethodNotAllowed)
	sendResponse(c, http.StatusMethodNotAllowed, message, nil, nil, nil)
	c.Abort()
}

// File Response Functions

type FileType string

const (
	FileTypeExcel FileType = "excel"
	FileTypePDF   FileType = "pdf"
	FileTypeCSV   FileType = "csv"
	FileTypeZip   FileType = "zip"
	FileTypeImage FileType = "image"
	FileTypeJSON  FileType = "json"
)

// getContentType returns content type based on file extension
func getContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))

	contentTypes := map[string]string{
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".xls":  "application/vnd.ms-excel",
		".pdf":  "application/pdf",
		".csv":  "text/csv",
		".zip":  "application/zip",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".json": "application/json",
		".txt":  "text/plain",
	}

	if contentType, exists := contentTypes[ext]; exists {
		return contentType
	}

	return "application/octet-stream" // default binary
}

// ResponseFile sends file from bytes with proper headers
func ResponseFile(c *gin.Context, fileBytes *bytes.Buffer, fileName string, inline bool) {
	defer fileBytes.Reset()

	contentType := getContentType(fileName)

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Type", contentType)

	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	c.Header("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, fileName))
	c.Header("Content-Length", fmt.Sprintf("%d", fileBytes.Len()))
	c.Data(http.StatusOK, contentType, fileBytes.Bytes())
}

// ResponseFileAttachment sends file as download attachment
func ResponseFileAttachment(c *gin.Context, fileBytes *bytes.Buffer, fileName string) {
	ResponseFile(c, fileBytes, fileName, false)
}

// ResponseFileInline sends file to be displayed inline (e.g., PDF in browser)
func ResponseFileInline(c *gin.Context, fileBytes *bytes.Buffer, fileName string) {
	ResponseFile(c, fileBytes, fileName, true)
}

// Validation Error Formatters

// FormatValidationError mengkonversi validator error menjadi format yang user-friendly
func FormatValidationError(err error, trans ut.Translator) []ValidationError {
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		// Handle unknown field error
		if strings.HasPrefix(err.Error(), "unknown_field_") {
			fieldName := strings.TrimPrefix(err.Error(), "unknown_field_")
			return []ValidationError{
				{
					Field:   fieldName,
					Tag:     "unknown",
					Message: fmt.Sprintf("Field '%s' is not allowed", fieldName),
				},
			}
		}

		// Handle general error
		return []ValidationError{
			{
				Field:   "general",
				Tag:     "error",
				Message: err.Error(),
			},
		}
	}

	result := make([]ValidationError, len(ve))
	for i, fe := range ve {
		result[i] = ValidationError{
			Field: fe.Field(),
			Tag:   fe.Tag(),

			Message: fe.Translate(trans),
		}
	}
	return result
}

func FormatValidationErrorSimple(err error, trans ut.Translator) map[string]string {
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	result := make(map[string]string)

	if !errors.As(err, &ve) {
		if strings.HasPrefix(err.Error(), "unknown_field_") {
			fieldName := strings.TrimPrefix(err.Error(), "unknown_field_")
			result[fieldName] = "Field is not allowed"
		} else {
			result["error"] = err.Error()
		}
		return result
	}

	for _, fe := range ve {
		result[fe.Field()] = fe.Translate(trans)
	}
	return result
}

func FormatBindingError(err error, trans ut.Translator) *BindingError {
	if err == nil {
		return nil
	}

	errStr := err.Error()

	// Handle invalid query string format
	if errStr == "invalid_query_format" {
		return &BindingError{
			Type:    "query_syntax",
			Message: "Invalid query format",
		}
	}

	// Handle unknown field error
	if strings.HasPrefix(errStr, "unknown_field_") {
		field := strings.TrimPrefix(errStr, "unknown_field_")
		return &BindingError{
			Type:    "unknown_field",
			Field:   field,
			Message: fmt.Sprintf("Field '%s' is not allowed in the request", field),
		}
	}

	// Handle strict binding errors
	if strings.Contains(errStr, "unknown fields") {
		return &BindingError{
			Type:    "extra_fields",
			Message: "Request contains unknown or extra fields",
			Details: errStr,
		}
	}

	// Handle JSON syntax errors
	if strings.Contains(errStr, "invalid character") || strings.Contains(errStr, "unexpected end of JSON") {
		return &BindingError{
			Type:    "json_syntax",
			Message: "Invalid JSON format in request body",
			Details: errStr,
		}
	}

	// Handle type mismatch errors
	if strings.Contains(errStr, "cannot unmarshal") {
		return &BindingError{
			Type:    "type_mismatch",
			Message: "Data type mismatch in request",
			Details: errStr,
		}
	}

	// Handle validation errors
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		return &BindingError{
			Type:    "validation",
			Message: "Validation failed",
			Details: FormatValidationError(err, trans),
		}
	}

	// Default error
	return &BindingError{
		Type:    "binding_error",
		Message: "Failed to bind request data",
		Details: errStr,
	}
}

func FormatBindingErrorSimple(err error, trans ut.Translator) map[string]string {
	if err == nil {
		return nil
	}

	result := make(map[string]string)
	errStr := err.Error()

	if errStr == "invalid_query_format" {
		result["error"] = "Invalid query format"
		return result
	}

	// Handle unknown field error
	if strings.HasPrefix(errStr, "unknown_field_") {
		field := strings.TrimPrefix(errStr, "unknown_field_")
		result["error"] = fmt.Sprintf("Field '%s' is not allowed", field)
		return result
	}

	// Handle strict binding errors
	if strings.Contains(errStr, "unknown fields") {
		result["error"] = "Request contains unknown or extra fields"
		return result
	}

	// Handle JSON syntax errors
	if strings.Contains(errStr, "invalid character") || strings.Contains(errStr, "unexpected end of JSON") {
		result["error"] = "Invalid JSON format"
		return result
	}

	// Handle validation errors
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		return FormatValidationErrorSimple(err, trans)
	}

	// Default error
	result["error"] = errStr
	return result
}
