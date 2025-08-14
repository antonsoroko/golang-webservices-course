package memory

import (
	"context"
	"errors"
	"redditclone/pkg/entity"
	"sync"

	"github.com/google/uuid"
)

type memoryStorage struct {
	data  map[string]entity.User
	mutex sync.RWMutex
}

var (
	ErrUserNotFound = errors.New("user not found")
)

// NewMemoryStorage создает новое хранилище данных в памяти.
func NewMemoryStorage() (*memoryStorage, error) {
	return &memoryStorage{
		data:  make(map[string]entity.User),
		mutex: sync.RWMutex{},
	}, nil
}

func (s *memoryStorage) Create(_ context.Context, user *entity.User) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user.ID = uuid.NewString()
	s.data[user.ID] = *user
	return nil
}

func (s *memoryStorage) GetByID(_ context.Context, id string) (entity.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	p, ok := s.data[id]
	if !ok {
		return entity.User{}, ErrUserNotFound
	}
	return p, nil
}

func (s *memoryStorage) GetByName(_ context.Context, name string) (entity.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, u := range s.data {
		if u.Username == name {
			return u, nil
		}
	}
	return entity.User{}, ErrUserNotFound
}

func (s *memoryStorage) GetAll(_ context.Context) ([]entity.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	users := make([]entity.User, 0, len(s.data))
	for _, p := range s.data {
		users = append(users, p)
	}
	return users, nil
}

func (s *memoryStorage) Update(_ context.Context, user entity.User) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	_, ok := s.data[user.ID]
	if !ok {
		return entity.ErrUserNotFound
	}

	s.data[user.ID] = user
	return nil
}

func (s *memoryStorage) Remove(_ context.Context, id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, id)
	return nil
}

func (s *memoryStorage) Close() error {
	return nil
}
