package request

type UserIDUri struct {
	ID int64 `uri:"id" validate:"required,min=1"`
}

type CreateUserReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,password_secure"`
}

type UpdateUserReq struct {
	Email    string `json:"email" validate:"omitempty,email"`
	Password string `json:"password" validate:"omitempty,password_secure"`
}
