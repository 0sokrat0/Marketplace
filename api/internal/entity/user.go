package entity

const (
	RoleAdmin = "Администратор"
	RoleUser  = "Пользователь"
)

type User struct {
	ID           int
	Login        string
	PasswordHash string
	Role         string
}

type Principal struct {
	ID   int
	Role string
}

type Session struct {
	Token string
	Login string
	Role  string
}
