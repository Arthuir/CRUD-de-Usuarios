package user

import "github.com/google/uuid"

// User é o modelo do usuário, com as tags JSON exigidas pela API.
type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

// Validate valida as regras do schema.
// Retorna uma mensagem de erro descritiva ou "" se estiver tudo ok.
func (u User) Validate() string {
	if len(u.FirstName) < 2 || len(u.FirstName) > 20 {
		return "first_name must be between 2 and 20 characters"
	}
	if len(u.LastName) < 2 || len(u.LastName) > 20 {
		return "last_name must be between 2 and 20 characters"
	}
	if len(u.Biography) < 20 || len(u.Biography) > 450 {
		return "biography must be between 20 and 450 characters"
	}
	return ""
}
