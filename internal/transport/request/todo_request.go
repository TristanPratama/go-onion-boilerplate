package request

type TodoIDUri struct {
	ID int64 `uri:"id" validate:"required,min=1"`
}

type CreateTodoReq struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description" validate:"required"`
	Completed   *bool  `json:"completed" validate:"omitempty"`
}

type UpdateTodoReq struct {
	Title       string `json:"title" validate:"omitempty"`
	Description string `json:"description" validate:"omitempty"`
	Completed   *bool  `json:"completed" validate:"omitempty"`
}
