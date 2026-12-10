package user

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

// Erros sentinela para o handler mapear status HTTP.
var (
	ErrNotFound = errors.New("user not found")
)

// Repository é o "banco de dados" em memória.
type Repository struct {
	mu   sync.RWMutex
	data map[uuid.UUID]User
}

// NewRepository cria um repositório vazio.
func NewRepository() *Repository {
	return &Repository{data: make(map[uuid.UUID]User)}
}

// FindAll retorna todos os usuários.
func (r *Repository) FindAll() []User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]User, 0, len(r.data))
	for _, u := range r.data {
		users = append(users, u)
	}
	return users
}

// FindByID retorna o usuário ou ErrNotFound.
func (r *Repository) FindByID(id uuid.UUID) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.data[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// Insert adiciona um novo usuário e devolve o registro com ID preenchido.
func (r *Repository) Insert(u User) User {
	r.mu.Lock()
	defer r.mu.Unlock()

	u.ID = uuid.New()
	r.data[u.ID] = u
	return u
}

// Update substitui os campos do usuário existente.
func (r *Repository) Update(id uuid.UUID, updates User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[id]; !ok {
		return User{}, ErrNotFound
	}

	updates.ID = id
	r.data[id] = updates
	return updates, nil
}

// Delete remove e devolve o usuário removido.
func (r *Repository) Delete(id uuid.UUID) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.data[id]
	if !ok {
		return User{}, ErrNotFound
	}
	delete(r.data, id)
	return u, nil
}
