package domain

type User struct {
	RealName string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserRepository interface {
	GetByUsername(username string) (*User, error)
}
