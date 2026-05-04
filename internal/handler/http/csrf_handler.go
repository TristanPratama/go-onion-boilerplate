package http

import (
	"go-onion-boilerplate/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"
)

type CSRFHandler struct{}

func NewCSRFHandler(r *gin.RouterGroup) {
	handler := &CSRFHandler{}

	r.GET("/csrf-token", handler.GetToken)
}

// GetToken godoc
// @Summary      Get CSRF token
// @Description  Get CSRF token for form submissions
// @Tags         csrf
// @Accept       json
// @Produce      json
// @Success      200 {object} response.SuccessResponse{data=map[string]string{csrf_token=string}}
// @Router       /csrf-token [get]
func (h *CSRFHandler) GetToken(c *gin.Context) {
	token := csrf.Token(c.Request)

	utils.ResponseSuccess(c, map[string]string{"csrf_token": token})
}
