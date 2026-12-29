package http

import (
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthUC domain.AuthUsecase
	Binder *utils.Binder
	Logger logger.Interface
}

func NewAuthHandler(authUC domain.AuthUsecase, b *utils.Binder, l logger.Interface) *AuthHandler {
	return &AuthHandler{
		AuthUC: authUC,
		Binder: b,
		Logger: l,
	}
}

// SignUp godoc
// @Summary      User Sign Up
// @Description  Register a new user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body request.SignUpReq true "Sign Up Request"
// @Success      201 {object} response.SuccessResponse
// @Failure      400 {object} response.ErrorResponse
// @Failure      422 {object} response.ValidationErrorResponse
// @Failure      500 {object} response.ErrorResponse
// @Failure      409 {object} response.ErrorResponse
// @Router       /api/v1/signup [post]
func (h *AuthHandler) SignUp(c *gin.Context) {
	var req request.SignUpReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	if err := h.AuthUC.SignUp(c.Request.Context(), &domain.SignUpInput{Email: req.Email, Password: req.Password}); err != nil {
		respondError(c, err)
		return
	}

	utils.ResponseCreated(c, nil)
}

// SignIn godoc
// @Summary      User Sign In
// @Description  Authenticate user and obtain JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body request.SignInReq true "Sign In Request"
// @Success      200 {object} response.SuccessResponse{data=map[string]string{token=string}}
// @Failure      400 {object} response.ErrorResponse
// @Failure      422 {object} response.ValidationErrorResponse
// @Failure      500 {object} response.ErrorResponse
// @Failure      401 {object} response.ErrorResponse
// @Router       /api/v1/signin [post]
func (h *AuthHandler) SignIn(c *gin.Context) {
	var req request.SignInReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	token, err := h.AuthUC.SignIn(c.Request.Context(), &domain.SignInInput{Email: req.Email, Password: req.Password})
	if err != nil {
		respondError(c, err)
		return
	}

	utils.ResponseSuccess(c, map[string]string{"token": token})
}
