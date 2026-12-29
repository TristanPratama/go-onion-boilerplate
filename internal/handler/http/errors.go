package http

import (
	"errors"
	"github.com/gin-gonic/gin"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/pkg/utils"
)

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		utils.ResponseUnauthorized(c, domain.ErrUnauthorized.Error())
	case errors.Is(err, domain.ErrConflict):
		utils.ResponseConflict(c, "email already exists", nil)
	case errors.Is(err, domain.ErrNotFound):
		utils.ResponseNotFound(c, "not found")
	default:
		utils.ResponseInternalServerError(c, "internal server error")
	}
}
