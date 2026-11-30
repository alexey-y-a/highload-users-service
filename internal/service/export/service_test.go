package export_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alexey-y-a/highload-users-service/internal/domain"
	exportservice "github.com/alexey-y-a/highload-users-service/internal/service/export"
)

type fakeLister struct {
	users []*domain.User
	err   error
}

func (f *fakeLister) GetAll(ctx context.Context) ([]*domain.User, error) {
	return f.users, f.err
}

type fakeStorage struct {
	key  string
	data []byte
	err  error
}

func (f *fakeStorage) PutJSON(ctx context.Context, key string, data []byte) error {
	f.key = key
	f.data = data

	return f.err
}

func (f *fakeStorage) Bucket() string {
	return "users-export"
}

func TestExport(t *testing.T) {
	storage := &fakeStorage{}
	lister := &fakeLister{
		users: []*domain.User{
			{ID: 1, Name: "Alice", Email: "alice@example.com"},
			{ID: 2, Name: "Bob", Email: "bob@example.com"},
		},
	}

	svc := exportservice.NewService(lister, storage)
	result, err := svc.Export(context.Background())
	if err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	if result.Bucket != "users-export" {
		t.Fatalf("Bucket = %q, want users-export", result.Bucket)
	}
	if result.Users != 2 {
		t.Fatalf("Users = %d, want 2", result.Users)
	}
	if !strings.HasPrefix(result.Key, "users/") {
		t.Fatalf("Key = %q, want users/ prefix", result.Key)
	}
	if !strings.Contains(string(storage.data), `"id":1`) {
		t.Fatalf("data = %q, want user 1", string(storage.data))
	}
}

func TestExportStorageUnavailable(t *testing.T) {
	svc := exportservice.NewService(&fakeLister{}, nil)

	_, err := svc.Export(context.Background())
	if !errors.Is(err, exportservice.ErrStorageUnavailable) {
		t.Fatalf("Export() error = %v, want ErrStorageUnavailable", err)
	}
}

func TestExportListError(t *testing.T) {
	listErr := errors.New("list failed")
	svc := exportservice.NewService(&fakeLister{err: listErr}, &fakeStorage{})

	_, err := svc.Export(context.Background())
	if !errors.Is(err, listErr) {
		t.Fatalf("Export() error = %v, want %v", err, listErr)
	}
}
