package memory

import (
	"context"
	"io"
	"redditclone/pkg/entity"
	"sync"

	"github.com/google/uuid"
)

type memoryStorage struct {
	data      map[string]entity.Session
	mutex     sync.RWMutex
	io.Closer // just an experiment
}

// NewMemoryStorage создает новое хранилище данных в памяти.
func NewMemoryStorage() (*memoryStorage, error) {
	return &memoryStorage{
		make(map[string]entity.Session),
		sync.RWMutex{},
		memoryStorageCloser{},
	}, nil
}

func (s *memoryStorage) Create(_ context.Context, userID string, ipAddress string) (entity.Session, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	session := entity.Session{
		ID:        uuid.NewString(),
		UserID:    userID,
		IPAddress: ipAddress,
	}
	s.data[session.ID] = session
	return session, nil
}

func (s *memoryStorage) GetByID(_ context.Context, id string) (entity.Session, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	session, ok := s.data[id]
	if !ok {
		return entity.Session{}, entity.ErrSessionNotFound
	}
	return session, nil
}

func (s *memoryStorage) GetAll(_ context.Context) ([]entity.Session, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	sessions := make([]entity.Session, 0, len(s.data))
	for _, session := range s.data {
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (s *memoryStorage) Update(_ context.Context, session entity.Session) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	_, ok := s.data[session.ID]
	if !ok {
		return entity.ErrSessionNotFound
	}

	s.data[session.ID] = session
	return nil
}

func (s *memoryStorage) Remove(_ context.Context, id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, id)
	return nil
}

/*func (s *memoryStorage) Close() error {
	return nil
}*/

// just an experiment
type memoryStorageCloser struct{}

func (s memoryStorageCloser) Close() error {
	return nil
}
