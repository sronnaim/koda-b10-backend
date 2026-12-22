package dto

type CreateUserBody struct {
	Email    string `json:"email" binding:"email,required"`
	FullName string `json:"fullName" binding:"min=2"`
	Password string `json:"password" binding:"required"`
}

type UpdateUserBody struct {
	Email    *string `json:"email" binding:"email"`
	FullName *string `json:"fullName" binding:"min=2"`
}

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
}
