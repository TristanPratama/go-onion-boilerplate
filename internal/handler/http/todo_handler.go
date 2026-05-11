package http

import (
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/constant"
	"go-onion-boilerplate/pkg/utils/helper"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	TodoUC domain.TodoUsecase
	Binder *utils.Binder
	Logger logger.Interface
}

func NewTodoHandler(todoUC domain.TodoUsecase, b *utils.Binder, l logger.Interface) *TodoHandler {
	return &TodoHandler{
		TodoUC: todoUC,
		Binder: b,
		Logger: l,
	}
}

// List godoc
// @Summary      Get list of todos
// @Description  Get paginated list of todos for current user
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        page     query    int     false  "Page number"           default(1)
// @Param        limit    query    int     false  "Items per page"        default(10)
// @Param        keyword  query    string  false  "Search keyword"
// @Param        sort     query    string  false  "Sort by field"         default(created_at)
// @Param        order    query    string  false  "Sort order (asc/desc)" default(desc)
// @Success      200  {object}  response.PaginationResponse{data=[]domain.Todo}
// @Failure      401  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Router       /api/v1/todo [get]
func (h *TodoHandler) List(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		utils.ResponseUnauthorized(c, "Unauthorized")
		return
	}

	var query request.PaginationQuery
	if err := h.Binder.BindQuery(c, &query); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	result, err := h.TodoUC.FindByUserID(
		c.Request.Context(),
		int64(userID),
		query.Page,
		query.Limit,
		query.Keyword,
		query.Sort,
		query.Order,
	)
	if err != nil {
		utils.ResponseInternalServerError(c, "Failed to get todos")
		return
	}

	utils.ResponsePagination(c, result.Data, result.Meta)
}

// GetByID godoc
// @Summary      Get todo by ID
// @Description  Get detailed information of a todo by ID for current user
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Todo ID"
// @Success      200  {object}  response.SuccessResponse{data=domain.Todo}
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Router       /api/v1/todo/{id} [get]
func (h *TodoHandler) GetByID(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		utils.ResponseUnauthorized(c, "Unauthorized")
		return
	}

	var reqUri request.TodoIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	todo, err := h.TodoUC.GetByID(c.Request.Context(), reqUri.ID)
	if err != nil {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}

	if todo.UserID != userID {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}

	utils.ResponseSuccess(c, todo)
}

// Create godoc
// @Summary      Create todo
// @Description  Create a new todo for current user
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        request body request.CreateTodoReq true "Create Todo Request"
// @Success      201  {object}  response.SuccessResponse{data=domain.Todo}
// @Failure      401  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/todo [post]
func (h *TodoHandler) Create(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		utils.ResponseUnauthorized(c, "Unauthorized")
		return
	}

	var req request.CreateTodoReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	completed := req.Completed
	if completed == nil {
		completed = helper.BoolPtr(false)
	}

	todo := &domain.Todo{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Completed:   completed,
	}

	created, err := h.TodoUC.Create(c.Request.Context(), todo)
	if err != nil {
		utils.ResponseInternalServerError(c, "Failed to create todo")
		return
	}

	utils.ResponseCreated(c, created)
}

// Update godoc
// @Summary      Update todo
// @Description  Update todo by ID for current user
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id      path int               true  "Todo ID"
// @Param        request body request.UpdateTodoReq true "Update Todo Request"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/todo/{id} [put]
func (h *TodoHandler) Update(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		utils.ResponseUnauthorized(c, "Unauthorized")
		return
	}

	var reqUri request.TodoIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	var req request.UpdateTodoReq
	if err := h.Binder.BindJSON(c, &req); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	if req.Title == "" && req.Description == "" && req.Completed == nil {
		utils.ResponseBadRequest(c, "No fields to update", nil)
		return
	}

	existing, err := h.TodoUC.GetByID(c.Request.Context(), reqUri.ID)
	if err != nil {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}
	if existing.UserID != userID {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}

	update := &domain.Todo{ID: existing.ID}
	if req.Title != "" {
		update.Title = req.Title
	}
	if req.Description != "" {
		update.Description = req.Description
	}
	if req.Completed != nil {
		update.Completed = req.Completed
	}

	if err := h.TodoUC.Update(c.Request.Context(), update); err != nil {
		utils.ResponseInternalServerError(c, "Failed to update todo")
		return
	}

	utils.ResponseSuccess(c, nil)
}

// Delete godoc
// @Summary      Delete todo
// @Description  Soft delete todo by ID for current user
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id   path int true "Todo ID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ValidationErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Security     JwtToken
// @Security     CsrfToken
// @Router       /api/v1/todo/{id} [delete]
func (h *TodoHandler) Delete(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		utils.ResponseUnauthorized(c, "Unauthorized")
		return
	}

	var reqUri request.TodoIDUri
	if err := h.Binder.BindUri(c, &reqUri); err != nil {
		utils.ResponseValidationError(c, h.Binder.FormatBindingError(err))
		return
	}

	existing, err := h.TodoUC.GetByID(c.Request.Context(), reqUri.ID)
	if err != nil {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}

	if existing.UserID != userID {
		utils.ResponseNotFound(c, constant.MsgFailedToRetrieveData)
		return
	}

	if err := h.TodoUC.Delete(c.Request.Context(), reqUri.ID); err != nil {
		utils.ResponseInternalServerError(c, "Failed to delete todo")
		return
	}

	utils.ResponseSuccess(c, nil)
}
