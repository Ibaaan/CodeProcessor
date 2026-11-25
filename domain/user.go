package domain

type UserKey any

type User struct {
	Id         uint64
	Name       string
	HashedPass []byte
}

type AuthRequest struct {
	Name     string `json:"username" validate:"required" minLength:"1"`
	Password string `json:"password" validate:"required" minLength:"1"`
}
