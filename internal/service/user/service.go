package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-y-a/highload-users-service/internal/audit"
	"github.com/alexey-y-a/highload-users-service/internal/domain"
)

type AuditRecorder interface {
	Record(event audit.Event)
}

type Service struct {
	repo  UserRepository
	audit AuditRecorder
}

func NewService(repo UserRepository, auditRecorder AuditRecorder) *Service {
	return &Service{repo: repo, audit: auditRecorder}
}

func (s *Service) Create(ctx context.Context, name, email string) (*domain.User, error) {
	user, err := domain.NewUser(name, email)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			return nil, ErrEmailAlreadyExists
		}

		return nil, fmt.Errorf("create user: %w", err)
	}

	s.audit.Record(audit.Event{
		Action: audit.ActionCreate,
		UserID: created.ID,
		Name:   created.Name,
		Email:  created.Email,
		At:     time.Now(),
	})

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (s *Service) GetAll(ctx context.Context) ([]*domain.User, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all users: %w", err)
	}

	return users, nil
}

func (s *Service) Update(ctx context.Context, id int64, name, email string) (*domain.User, error) {
	user, err := domain.NewUser(name, email)
	if err != nil {
		return nil, err
	}

	user.ID = id

	err = s.repo.Update(ctx, user)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		if errors.Is(err, ErrEmailAlreadyExists) {
			return nil, ErrEmailAlreadyExists
		}

		return nil, fmt.Errorf("update user: %w", err)
	}

	s.audit.Record(audit.Event{
		Action: audit.ActionUpdate,
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
		At:     time.Now(),
	})

	return user, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return ErrUserNotFound
		}

		return fmt.Errorf("delete user: %w", err)
	}

	s.audit.Record(audit.Event{
		Action: audit.ActionDelete,
		UserID: id,
		At:     time.Now(),
	})

	return nil
}
