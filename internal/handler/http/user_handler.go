package http

import (
	"strconv"

	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"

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
// @Param        page     query    int     false  "Page number"           default(1)
// @Param        limit    query    int     false  "Items per page"        default(10)
// @Param        keyword  query    string  false  "Search keyword"
// @Param        sort     query    string  false  "Sort by field"         default(id)
// @Param        order    query    string  false  "Sort order (asc/desc)" default(asc)
// @Success      200  {object}  utils.PaginationResponse{data=[]domain.User}
// @Failure      400  {object}  utils.ErrorResponse
// @Failure      422  {object}  utils.ValidationErrorResponse
// @Failure      500  {object}  utils.ErrorResponse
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

// GetByID godoc
// @Summary      Get user by ID
// @Description  Get detailed information of a user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  utils.SuccessResponse{data=domain.User}
// @Failure      400  {object}  utils.ErrorResponse
// @Failure      404  {object}  utils.ErrorResponse
// @Router       /api/v1/user/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ResponseBadRequest(c, "Invalid ID", nil)
		return
	}

	user, err := h.UserUC.GetByID(c, id)
	if err != nil {
		utils.ResponseNotFound(c, "User not found")
		return
	}

	utils.ResponseSuccess(c, user)
}
