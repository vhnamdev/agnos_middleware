package dto

type Login struct {
	UserName string `json:"user_name" form:"user_name" validate:"required"`
	Password string `json:"password" form:"password" validate:"required"`
}

type Create struct {
	UserName string `json:"user_name" form:"user_name" validate:"required"`
	Password string `json:"password" form:"password" validate:"required"`
	Hospital string `json:"hospital" form:"hospital" validate:"required"`
}
