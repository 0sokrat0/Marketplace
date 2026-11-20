package response

import "github.com/0sokrat0/marketplace/internal/entity"

type Auth struct {
	Token string `json:"token"`
	Login string `json:"login"`
	Role  string `json:"role"`
}

func NewAuth(s entity.Session) Auth {
	return Auth{Token: s.Token, Login: s.Login, Role: s.Role}
}
