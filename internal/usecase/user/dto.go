package user

type UpdateProfileInput struct {
	DisplayName string `json:"display_name" validate:"omitempty,max=50"`
	Bio         string `json:"bio" validate:"omitempty,max=160"`
	Username    string `json:"username" validate:"omitempty,min=3,max=30,alphanum_dash"`
	IsPublic    *bool  `json:"is_public"`
}

type CheckUsernameInput struct {
	Username string `json:"username" form:"username" validate:"required,min=3,max=30"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

type DeleteAccountInput struct {
	Password string `json:"password" validate:"required"`
}