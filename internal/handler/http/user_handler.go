package http

import (
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/constant"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserUC domain.UserUsecase
	Binder *utils.Binder
	Logger logger.Interface
}

func NewUserHandler(userUC domain.UserUsecase, b *utils.Binder, l logger.Interface) *UserHandler {
	return &UserHandler{
		UserUC: userUC,
		Binder: b,
		Logger: l,
	}
}

// List godoc
// @Summary      Get list of users
// @Description  Get paginated list of users with optional filtering
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        page		query	int		false	"Page number"			default(1)
// @Param        limit		query	int		false	"Items per page"		default(10)
// @Param        sort		query	string 	false	"Sort by field"			default(id)
// @Param        order		query	string 	false	"Sort order (asc/desc)"	default(asc)
// @Param        keyword	query	string 	false	"Search keyword"
// @Success      200	{object}  response.PaginationResponse{data=[]domain.User}
// @Failure      400	{object}  response.ErrorResponse
// @Failure      422	{object}  response.ValidationErrorResponse
// @Failure      500	{object}  response.ErrorResponse
// @Security     JwtToken
// @Router       /api/v1/user [get]
func (h *UserHandler) List(c *gin.Context) {
	var query request.PaginationQuery
	if err := h.Binder.BindQuery(c, &query); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	result, err := h.UserUC.List(
		c.Request.Context(),
		query.Page,
		query.Limit,
		query.Keyword,
		query.Sort,
		query.Order,
	)
	if err != nil {
		utils.ResponseInternalServerError(c, "Failed to get users")
		return
	}

	utils.ResponsePagination(c, result.Data, result.Meta)

}

// FindAll godoc
// @Summary      Get all users
// @Description  Get all users (non-paginated)
// @Tags         users
// @Accept       json
// @Produce      json
// @Success      200	{object}  response.SuccessResponse{data=[]domain.User}
// @Failure      400	{object}  response.ErrorResponse
// @Failure      422	{object}  response.ValidationErrorResponse
// @Failure      500	{object}  response.ErrorResponse
// @Security     JwtToken
// @Router       /api/v1/user/all [get]
func (h *UserHandler) FindAll(c *gin.Context) {
	users, err := h.UserUC.FindAll(c.Request.Context())
	if err != nil {
		utils.ResponseInternalServerError(c, "Failed to get users")
		return
	}

	utils.ResponseSuccess(c, users)
}

// Create godoc
// @Summary      Create user
// @Description  Create a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request body request.CreateUserReq true "Create User Request"
// @Success      201  {object}  response.SuccessResponse{data=domain.User}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/user [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req request.CreateUserReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	user := &domain.User{Email: req.Email, Password: req.Password}
	created, err := h.UserUC.Create(c.Request.Context(), user)
	if err != nil {
		utils.ResponseBadRequest(c, constant.MsgFailedToRetrieveData, err.Error())
		return
	}

	utils.ResponseCreated(c, created)
}

// Update godoc
// @Summary      Update user
// @Description  Update user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id	path 	int	true	"User ID"
// @Param        request body request.UpdateUserReq true "Update User Request"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/user/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	var reqUri request.UserIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	var req request.UpdateUserReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	if req.Email == "" && req.Password == "" {
		utils.ResponseBadRequest(c, "No fields to update", nil)
		return
	}

	user := &domain.User{ID: uint64(reqUri.ID), Email: req.Email, Password: req.Password}
	if err := h.UserUC.Update(c.Request.Context(), user); err != nil {
		utils.ResponseInternalServerError(c, constant.MsgFailedToRetrieveData+" : "+err.Error())
		return
	}

	utils.ResponseSuccess(c, nil)
}

// Delete godoc
// @Summary      Delete user
// @Description  Soft delete user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path int true "User ID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/user/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	var reqUri request.UserIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	if err := h.UserUC.Delete(c.Request.Context(), reqUri.ID); err != nil {
		utils.ResponseNotFound(c, err.Error())
		return
	}

	utils.ResponseSuccess(c, nil)
}

// GetByID godoc
// @Summary      Get user by ID
// @Description  Get detailed information of a user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  response.SuccessResponse{data=domain.User}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Security     JwtToken
// @Router       /api/v1/user/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	var reqUri request.UserIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	user, err := h.UserUC.GetByID(c.Request.Context(), int64(reqUri.ID))
	if err != nil {
		utils.ResponseNotFound(c, err.Error())
		return
	}

	utils.ResponseSuccess(c, user)
}
