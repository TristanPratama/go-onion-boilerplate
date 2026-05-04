package response

import (
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/pkg/utils"
)

// SuccessResponse for Swagger documentation
// @Description Standard success response
type SuccessResponse struct {
	Status  int         `json:"status" example:"200"`
	Message string      `json:"message" example:"success"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse for Swagger documentation
// @Description Standard error response
type ErrorResponse struct {
	Status  int         `json:"status" example:"400"`
	Message string      `json:"message" example:"Bad Request"`
	Errors  interface{} `json:"errors,omitempty"`
}

// PaginationResponse for Swagger documentation
// @Description Paginated list response
type PaginationResponse struct {
	Status  int              `json:"status" example:"200"`
	Message string           `json:"message" example:"success"`
	Data    interface{}      `json:"data,omitempty"`
	Meta    *domain.MetaData `json:"meta,omitempty"`
}

// ValidationErrorResponse for Swagger documentation
// @Description Validation error response
type ValidationErrorResponse struct {
	Status  int                     `json:"status" example:"422"`
	Message string                  `json:"message" example:"validation_error"`
	Errors  []utils.ValidationError `json:"errors,omitempty"`
}
