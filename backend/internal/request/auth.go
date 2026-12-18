package request

type Login struct {
	UserName     string `json:"username"`
	PasswordHash string `json:"password_hash"`
}
