package user_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/alexey-y-a/highload-users-service/internal/audit"
	"github.com/alexey-y-a/highload-users-service/internal/domain"
	"github.com/alexey-y-a/highload-users-service/internal/repository/memory"
	userservice "github.com/alexey-y-a/highload-users-service/internal/service/user"
)

func TestServiceCreate(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	created, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("Create() ID = %d", created.ID)
	}

	_, err = svc.Create(ctx, "Alice", "alice@example.com")
	if !errors.Is(err, userservice.ErrEmailAlreadyExists) {
		t.Fatalf("Create() error = %v, want ErrEmailAlreadyExists", err)
	}

	_, err = svc.Create(ctx, "", "bob@example.com")
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("Create() error = %v, want ErrEmptyName", err)
	}
}

func TestServiceGetByID(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	created, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.Email != "alice@example.com" {
		t.Fatalf("GetByID() email = %q", got.Email)
	}

	_, err = svc.GetByID(ctx, 999)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrUserNotFound", err)
	}
}

func TestServiceGetAll(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	_, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	_, err = svc.Create(ctx, "Bob", "bob@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	users, err := svc.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("GetAll() users len = %d, want 2", len(users))
	}
	if users[0].ID != 1 {
		t.Fatalf("GetAll() users[0].ID = %d, want 1", users[0].ID)
	}
	if users[1].ID != 2 {
		t.Fatalf("GetAll() users[1].ID = %d, want 2", users[1].ID)
	}
}

func TestServiceUpdate(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	alice, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	bob, err := svc.Create(ctx, "Bob", "bob@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	updated, err := svc.Update(ctx, alice.ID, "Alice Updated", "alice@example.com")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Name != "Alice Updated" {
		t.Fatalf("Update() name = %v, want %v", updated.Name, "Alice Updated")
	}

	got, err := svc.GetByID(ctx, alice.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.Name != "Alice Updated" {
		t.Fatalf("GetByID() name = %v, want %v", got.Name, "Alice Updated")
	}

	_, err = svc.Update(ctx, bob.ID, "Bob", "alice@example.com")
	if !errors.Is(err, userservice.ErrEmailAlreadyExists) {
		t.Fatalf("Update() error = %v, want ErrEmailAlreadyExists", err)
	}

	_, err = svc.Update(ctx, alice.ID, "", "alice@example.com")
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("Update() error = %v, want ErrEmptyName", err)
	}

	_, err = svc.Update(ctx, 999, "Missing", "missing@example.com")
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("Update() error = %v, want ErrUserNotFound", err)
	}
}

func TestServiceDelete(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	created, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	err = svc.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err = svc.GetByID(ctx, created.ID)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrUserNotFound", err)
	}

	err = svc.Delete(ctx, created.ID)
	if !errors.Is(err, userservice.ErrUserNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrUserNotFound", err)
	}
}

func newService() *userservice.Service {
	repo := memory.NewInMemoryUserRepository()

	return userservice.NewService(repo, &fakeAudit{})
}

type fakeAudit struct {
	mu     sync.Mutex
	events []audit.Event
}

func (f *fakeAudit) Record(event audit.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.events = append(f.events, event)
}

func (f *fakeAudit) Events() []audit.Event {
	f.mu.Lock()
	defer f.mu.Unlock()

	events := make([]audit.Event, len(f.events))
	copy(events, f.events)

	return events
}

func TestServiceAuditEvents(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	auditRecorder := &fakeAudit{}
	svc := userservice.NewService(repo, auditRecorder)
	ctx := context.Background()

	created, err := svc.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	_, err = svc.Update(ctx, created.ID, "Alice Updated", "alice@example.com")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	err = svc.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	events := auditRecorder.Events()
	if len(events) != 3 {
		t.Fatalf("audit events = %d, want 3", len(events))
	}

	if events[0].Action != audit.ActionCreate {
		t.Fatalf("events[0].Action = %q, want %q", events[0].Action, audit.ActionCreate)
	}
	if events[1].Action != audit.ActionUpdate {
		t.Fatalf("events[1].Action = %q, want %q", events[1].Action, audit.ActionUpdate)
	}
	if events[2].Action != audit.ActionDelete {
		t.Fatalf("events[2].Action = %q, want %q", events[2].Action, audit.ActionDelete)
	}
}
