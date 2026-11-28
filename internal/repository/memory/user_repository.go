package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/alexey-y-a/highload-users-service/internal/domain"
	userservice "github.com/alexey-y-a/highload-users-service/internal/service/user"
)

type InMemoryUserRepository struct {
	mu     sync.RWMutex
	users  map[int64]*domain.User
	emails map[string]int64
	nextID int64
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:  make(map[int64]*domain.User),
		emails: make(map[string]int64),
	}
}

func (r *InMemoryUserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.emails[user.Email]
	if exists {
		return nil, userservice.ErrEmailAlreadyExists
	}

	r.nextID++

	stored := cloneUser(user)
	stored.ID = r.nextID

	r.users[stored.ID] = stored
	r.emails[stored.Email] = stored.ID

	return cloneUser(stored), nil
}

func (r *InMemoryUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, userservice.ErrUserNotFound
	}

	return cloneUser(user), nil
}

func (r *InMemoryUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.emails[email]
	if !exists {
		return nil, userservice.ErrUserNotFound
	}

	return cloneUser(r.users[id]), nil
}

func (r *InMemoryUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]*domain.User, 0, len(r.users))

	for _, user := range r.users {
		users = append(users, cloneUser(user))
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].ID < users[j].ID
	})

	return users, nil
}

func (r *InMemoryUserRepository) Update(ctx context.Context, user *domain.User) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.users[user.ID]
	if !exists {
		return userservice.ErrUserNotFound
	}

	if existing.Email != user.Email {
		id, emailExists := r.emails[user.Email]
		if emailExists && id != user.ID {
			return userservice.ErrEmailAlreadyExists
		}

		delete(r.emails, existing.Email)
		r.emails[user.Email] = user.ID
	}

	r.users[user.ID] = user

	return err
}

func (r *InMemoryUserRepository) Delete(ctx context.Context, id int64) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return userservice.ErrUserNotFound
	}

	delete(r.users, id)
	delete(r.emails, user.Email)

	return nil
}

func cloneUser(user *domain.User) *domain.User {
	if user == nil {
		return nil
	}

	cloned := *user

	return &cloned
}
