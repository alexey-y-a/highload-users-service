package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/alexey-y-a/highload-users-service/internal/domain"
	userservice "github.com/alexey-y-a/highload-users-service/internal/service/user"
)

func TestCreate(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	first, err := repo.Create(ctx, mustUser(t, "Alice", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if first.ID != 1 {
		t.Fatalf("Create() ID = %d, want 1", first.ID)
	}

	first.Name = "Changed"
	stored, err := repo.GetByID(ctx, first.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if stored.Name != "Alice" {
		t.Fatalf("stored name = %s, want Alice", stored.Name)
	}

	second, err := repo.Create(ctx, mustUser(t, "Bob", "bob@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if second.ID != 2 {
		t.Fatalf("Create() ID = %d, want 2", second.ID)
	}

	_, err = repo.Create(ctx, mustUser(t, "Alice 2", "alice@example.com"))
	if !errors.Is(err, userservice.ErrEmailAlreadyExists) {
		t.Fatalf("Create() error = %v, want ErrEmailAlreadyExists ", err)
	}
}

func TestGetByID(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	created, err := repo.Create(ctx, mustUser(t, "Alice", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.Email != "alice@example.com" {
		t.Fatalf("GetByID() email = %q", got.Email)
	}

	_, err = repo.GetByID(ctx, 999)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrUserNotFound", err)
	}
}

func TestGetByEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	_, err := repo.Create(ctx, mustUser(t, "Alice", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("GetByEmail() error = %v", err)
	}
	if got.Name != "Alice" {
		t.Fatalf("GetByEmail() name = %q", got.Name)
	}

	_, err = repo.GetByEmail(ctx, "unknown@example.com")
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByEmail() error = %v, want ErrUserNotFound", err)
	}
}

func TestGetaAll(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	users, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(users) != 0 {
		t.Fatalf("GetAll() len = %d, want 0", len(users))
	}

	for i := 1; i <= 3; i++ {
		_, createErr := repo.Create(ctx, mustUser(t, fmt.Sprintf("User %d", i), fmt.Sprintf("user%d@example.com", i)))
		if createErr != nil {
			t.Fatalf("Create() error = %v", createErr)
		}
	}

	users, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(users) != 3 {
		t.Fatalf("GetAll() len = %d, want 3", len(users))
	}
	for i, user := range users {
		wantID := int64(i + 1)
		if user.ID != wantID {
			t.Fatalf("GetAll() users[%d].ID = %d, want %d", i, user.ID, wantID)
		}
	}
}

func TestUpdate(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	alice, err := repo.Create(ctx, mustUser(t, "Alice", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	bob, err := repo.Create(ctx, mustUser(t, "Bob", "bob@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	alice.Name = "Alice Updated"
	err = repo.Update(ctx, alice)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, alice.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.Name != "Alice Updated" {
		t.Fatalf("GetByID() name = %q, want Alice Updated", got.Name)
	}

	bob.Email = "alice@example.com"
	err = repo.Update(ctx, bob)
	if !errors.Is(err, userservice.ErrEmailAlreadyExists) {
		t.Fatalf("Update() error = %v, want ErrEmailAlreadyExists ", err)
	}

	bob.Email = "bob@example.com"
	err = repo.Update(ctx, bob)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	missing := &domain.User{ID: 999, Name: "Missing", Email: "missing@example.com"}
	err = repo.Update(ctx, missing)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("Update() error = %v, want ErrUserNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	created, err := repo.Create(ctx, mustUser(t, "Alice", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	err = repo.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrUserNotFound", err)
	}

	_, err = repo.Create(ctx, mustUser(t, "Alice New", "alice@example.com"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	err = repo.Delete(ctx, created.ID)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("Delete() error = %v, want ErrUserNotFound", err)
	}
}

func TestConcurrentCreate(t *testing.T) {
	const workers = 100

	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	users := make([]*domain.User, workers)

	for i := range users {
		users[i] = mustUser(t, fmt.Sprintf("User %d", i), fmt.Sprintf("user%d@example.com", i))
	}

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range users {
		go func(user *domain.User) {
			defer wg.Done()

			_, err := repo.Create(ctx, user)
			if err != nil {
				t.Errorf("Create() error = %v", err)
			}
		}(users[i])
	}

	wg.Wait()

	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if len(all) != workers {
		t.Fatalf("GetAll() len = %d, want %d", len(all), workers)
	}

	ids := make(map[int64]struct{}, len(all))
	for _, user := range all {
		_, exists := ids[user.ID]
		if exists {
			t.Fatalf("duplicate ID = %d", user.ID)
		}
		ids[user.ID] = struct{}{}
	}
}

func mustUser(t *testing.T, name, email string) *domain.User {
	t.Helper()

	user, err := domain.NewUser(name, email)
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}

	return user
}
