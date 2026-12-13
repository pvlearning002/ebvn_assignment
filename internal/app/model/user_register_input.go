package model

type UserRegisterInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=3"`
	Email    string `json:"email"`
	FName    string `json:"first_name"`
	MName    string `json:"middle_name"`
	LName    string `json:"last_name"`
}
