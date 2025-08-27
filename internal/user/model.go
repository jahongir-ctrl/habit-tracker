package user

type User struct {
	ID           int64  `bd:"id"`
	Username     string `bd:"username"`
	Email        string `bd:"email"`
	PasswordHash string `bd:"password_hash"`
	Role         string `bd:"role"`
}
