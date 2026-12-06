package model

// UserResponse contains only fields that are safe to return from the API.
type UserResponse struct {
	ID       string `json:"id"`
	OrderNo  int    `json:"order_no"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FName    string `json:"first_name"`
	MName    string `json:"middle_name"`
	LName    string `json:"last_name"`
}

func NewUserResponse(user *User) UserResponse {
	return UserResponse{
		ID:       user.ID.String(),
		OrderNo:  user.OrderNo,
		Username: user.Username,
		Email:    user.Email,
		FName:    user.FName,
		MName:    user.MName,
		LName:    user.LName,
	}
}
