package user_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexey-y-a/highload-users-service/internal/domain"
	userhandler "github.com/alexey-y-a/highload-users-service/internal/handler/user"
	userservice "github.com/alexey-y-a/highload-users-service/internal/service/user"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type fakeUserService struct {
	createFn  func(ctx context.Context, name, email string) (*domain.User, error)
	getByIDFn func(ctx context.Context, id int64) (*domain.User, error)
	getAllFn  func(ctx context.Context) ([]*domain.User, error)
	updateFn  func(ctx context.Context, id int64, name, email string) (*domain.User, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (f *fakeUserService) Create(ctx context.Context, name, email string) (*domain.User, error) {
	return f.createFn(ctx, name, email)
}

func (f *fakeUserService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return f.getByIDFn(ctx, id)
}

func (f *fakeUserService) GetAll(ctx context.Context) ([]*domain.User, error) {
	return f.getAllFn(ctx)
}

func (f *fakeUserService) Update(ctx context.Context, id int64, name, email string) (*domain.User, error) {
	return f.updateFn(ctx, id, name, email)
}

func (f *fakeUserService) Delete(ctx context.Context, id int64) error {
	return f.deleteFn(ctx, id)
}

func newTestHandler(svc userhandler.UserService) *userhandler.Handler {
	logger := logrus.New()
	logger.SetOutput(io.Discard)

	return userhandler.NewHandler(svc, logger.WithField("service", "test"))
}

func performRequest(t *testing.T, svc userhandler.UserService, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	router := mux.NewRouter()
	newTestHandler(svc).RegisterRoutes(router)

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	return recorder
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		svc          *fakeUserService
		wantStatus   int
		wantContains string
	}{
		{
			name: "success",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			svc: &fakeUserService{
				createFn: func(_ context.Context, name, email string) (*domain.User, error) {
					return &domain.User{ID: 1, Name: name, Email: email}, nil
				},
			},
			wantStatus:   http.StatusCreated,
			wantContains: `"id":1`,
		},
		{
			name:         "invalid_json",
			body:         `{`,
			svc:          &fakeUserService{},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid request body",
		},
		{
			name: "validation_error",
			body: `{"name":"","email":"alice@example.com"}`,
			svc: &fakeUserService{
				createFn: func(_ context.Context, _, _ string) (*domain.User, error) {
					return nil, domain.ErrEmptyName
				},
			},
			wantStatus:   http.StatusBadRequest,
			wantContains: "name is required",
		},
		{
			name: "duplicate_email",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			svc: &fakeUserService{
				createFn: func(_ context.Context, _, _ string) (*domain.User, error) {
					return nil, userservice.ErrEmailAlreadyExists
				},
			},
			wantStatus:   http.StatusConflict,
			wantContains: "email already exists",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRequest(t, test.svc, http.MethodPost, "/api/users", test.body)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			if !strings.Contains(recorder.Body.String(), test.wantContains) {
				t.Fatalf("body = %q, want contains %q", recorder.Body.String(), test.wantContains)
			}
		})
	}
}

func TestGetUserByID(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		svc          *fakeUserService
		wantStatus   int
		wantContains string
	}{
		{
			name: "success",
			path: "/api/users/1",
			svc: &fakeUserService{
				getByIDFn: func(_ context.Context, id int64) (*domain.User, error) {
					return &domain.User{ID: id, Name: "Alice", Email: "alice@example.com"}, nil
				},
			},
			wantStatus:   http.StatusOK,
			wantContains: `"id":1`,
		},
		{
			name:         "invalid_id",
			path:         "/api/users/abc",
			svc:          &fakeUserService{},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid user id",
		},
		{
			name: "not_found",
			path: "/api/users/999",
			svc: &fakeUserService{
				getByIDFn: func(_ context.Context, _ int64) (*domain.User, error) {
					return nil, userservice.ErrUserNotFound
				},
			},
			wantStatus:   http.StatusNotFound,
			wantContains: "user not found",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRequest(t, test.svc, http.MethodGet, test.path, "")

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			if !strings.Contains(recorder.Body.String(), test.wantContains) {
				t.Fatalf("body = %q, want contains %q", recorder.Body.String(), test.wantContains)
			}
		})
	}
}

func TestGetAllUsers(t *testing.T) {
	svc := &fakeUserService{
		getAllFn: func(_ context.Context) ([]*domain.User, error) {
			return []*domain.User{
				{ID: 1, Name: "Alice", Email: "alice@example.com"},
				{ID: 2, Name: "Bob", Email: "bob@example.com"},
			}, nil
		},
	}

	recorder := performRequest(t, svc, http.MethodGet, "/api/users", "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	body := recorder.Body.String()
	if !strings.Contains(body, `"id":1`) {
		t.Fatalf("body = %q, want id 1", body)
	}
	if !strings.Contains(body, `"id":2`) {
		t.Fatalf("body = %q, want id 2", body)
	}
}

func TestUpdateUser(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		body         string
		svc          *fakeUserService
		wantStatus   int
		wantContains string
	}{
		{
			name: "success",
			path: "/api/users/1",
			body: `{"name":"Alice Updated","email":"alice@example.com"}`,
			svc: &fakeUserService{
				updateFn: func(_ context.Context, id int64, name, email string) (*domain.User, error) {
					return &domain.User{ID: id, Name: name, Email: email}, nil
				},
			},
			wantStatus:   http.StatusOK,
			wantContains: `"name":"Alice Updated"`,
		},
		{
			name:         "invalid_id",
			path:         "/api/users/abc",
			body:         `{"name":"Alice","email":"alice@example.com"}`,
			svc:          &fakeUserService{},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid user id",
		},
		{
			name: "duplicate_email",
			path: "/api/users/1",
			body: `{"name":"Alice","email":"bob@example.com"}`,
			svc: &fakeUserService{
				updateFn: func(_ context.Context, _ int64, _, _ string) (*domain.User, error) {
					return nil, userservice.ErrEmailAlreadyExists
				},
			},
			wantStatus:   http.StatusConflict,
			wantContains: "email already exists",
		},
		{
			name: "not_found",
			path: "/api/users/999",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			svc: &fakeUserService{
				updateFn: func(_ context.Context, _ int64, _, _ string) (*domain.User, error) {
					return nil, userservice.ErrUserNotFound
				},
			},
			wantStatus:   http.StatusNotFound,
			wantContains: "user not found",
		},
		{
			name:         "invalid_json",
			path:         "/api/users/1",
			body:         `{`,
			svc:          &fakeUserService{},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid request body",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRequest(t, test.svc, http.MethodPut, test.path, test.body)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			if !strings.Contains(recorder.Body.String(), test.wantContains) {
				t.Fatalf("body = %q, want contains %q", recorder.Body.String(), test.wantContains)
			}
		})
	}
}

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		svc          *fakeUserService
		wantStatus   int
		wantContains string
	}{
		{
			name: "success",
			path: "/api/users/1",
			svc: &fakeUserService{
				deleteFn: func(_ context.Context, _ int64) error {
					return nil
				},
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:         "invalid_id",
			path:         "/api/users/abc",
			svc:          &fakeUserService{},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid user id",
		},
		{
			name: "not_found",
			path: "/api/users/999",
			svc: &fakeUserService{
				deleteFn: func(_ context.Context, _ int64) error {
					return userservice.ErrUserNotFound
				},
			},
			wantStatus:   http.StatusNotFound,
			wantContains: "user not found",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRequest(t, test.svc, http.MethodDelete, test.path, "")

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			if test.wantContains != "" && !strings.Contains(recorder.Body.String(), test.wantContains) {
				t.Fatalf("body = %q, want contains %q", recorder.Body.String(), test.wantContains)
			}
		})
	}
}
