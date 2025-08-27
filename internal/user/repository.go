package user

import "database/sql"

//UsersRepository управляет доступом к таблице Users

type UsersRepository struct {
	db *sql.DB
}

//NewUserRepository - создает новый репозиторий (юзера)

func NewUsersRepository(db *sql.DB) *UsersRepository {
	return &UsersRepository{db: db}
}

//CreateUser - создает нового юзера в базу

func (r *UsersRepository) CreateUser(user *User) error {
	query := `
INSERT INTO users (username, email, password, role)
VALUES (?, ?, ?, ?)
RETURNING id
`
	return r.db.QueryRow(query, user.Username, user.Email, user.PasswordHash, user.Role).Scan(&user.ID)
}

//GetUserByEmail - находит юзера по Эмейл

func (r *UsersRepository) FindUserByEmail(email string) (*User, error) {
	var user User
	err := r.db.Get(&user, "SELECT * FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

//GetUserByID - находит юзера по ID

func (r *UsersRepository) FindUserByID(id int) (*User, error) {
	var user User
	err := r.db.Get(&user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

//GetUserByUsername

func (r *UsersRepository) FindUserByUsername(username string) (*User, error) {
	var user User
	err := r.db.Get(&user, "SELECT * FROM users WHERE username = $1", username)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
