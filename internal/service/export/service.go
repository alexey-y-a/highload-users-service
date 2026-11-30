package export

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-y-a/highload-users-service/internal/domain"
)

var ErrStorageUnavailable = errors.New("storage unavailable")

type UserLister interface {
	GetAll(ctx context.Context) ([]*domain.User, error)
}

type Storage interface {
	PutJSON(ctx context.Context, key string, data []byte) error
	Bucket() string
}

type Result struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Users  int    `json:"users"`
}

type Service struct {
	users   UserLister
	storage Storage
}

func NewService(users UserLister, storage Storage) *Service {
	return &Service{
		users:   users,
		storage: storage,
	}
}

func (s *Service) Export(ctx context.Context) (Result, error) {
	if s.storage == nil {
		return Result{}, ErrStorageUnavailable
	}

	users, err := s.users.GetAll(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("list users: %w", err)
	}

	payload, err := json.Marshal(users)
	if err != nil {
		return Result{}, fmt.Errorf("marshal users: %w", err)
	}

	key := fmt.Sprintf("users/%s.json", time.Now().UTC().Format("20060102T150405Z"))

	err = s.storage.PutJSON(ctx, key, payload)
	if err != nil {
		return Result{}, fmt.Errorf("upload export: %w", err)
	}

	return Result{
		Bucket: s.storage.Bucket(),
		Key:    key,
		Users:  len(users),
	}, nil
}
