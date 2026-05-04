package request

type TodoIDUri struct {
	ID int64 `uri:"id" binding:"required" validate:"required,min=1"`
}

type CreateTodoReq struct {
	Title       string `json:"title" binding:"required" validate:"required"`
	Description string `json:"description" binding:"required" validate:"required"`
	Completed   *bool  `json:"completed" binding:"omitempty" validate:"omitempty"`
}

type UpdateTodoReq struct {
	Title       string `json:"title" binding:"omitempty" validate:"omitempty"`
	Description string `json:"description" binding:"omitempty" validate:"omitempty"`
	Completed   *bool  `json:"completed" binding:"omitempty" validate:"omitempty"`
}
