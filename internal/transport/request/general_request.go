package request

type PaginationQuery struct {
	Page    int    `form:"page" binding:"omitempty" validate:"omitempty,min=1"`
	Limit   int    `form:"limit" binding:"omitempty" validate:"omitempty,min=1,max=1000"`
	Keyword string `form:"keyword" binding:"omitempty" validate:"omitempty,max=100"`
	Sort    string `form:"sort" binding:"omitempty" validate:"omitempty,max=50"`
	Order   string `form:"order" binding:"omitempty" validate:"omitempty,oneof=asc desc ASC DESC"`
}
