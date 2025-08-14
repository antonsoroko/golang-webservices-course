package memory

import (
	"cmp"
	"context"
	"redditclone/pkg/entity"
	"slices"
	"sync"

	"github.com/google/uuid"
)

type memoryStorage struct {
	data  map[string]entity.Post
	mutex sync.RWMutex
}

// NewMemoryStorage создает новое хранилище данных в памяти.
func NewMemoryStorage() (*memoryStorage, error) {
	return &memoryStorage{
		data: make(map[string]entity.Post),
	}, nil
}

func (s *memoryStorage) Create(_ context.Context, p *entity.Post) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	p.ID = uuid.NewString()
	s.data[p.ID] = *p
	return nil
}

func (s *memoryStorage) Update(_ context.Context, p entity.Post) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[p.ID] = p
	return nil
}

func (s *memoryStorage) UpdateViews(ctx context.Context, id string, views int) error {
	p, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	p.Views = views
	return s.Update(ctx, p)
}

func (s *memoryStorage) Remove(_ context.Context, id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, id)
	return nil
}

func (s *memoryStorage) GetByID(_ context.Context, id string) (entity.Post, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	p, ok := s.data[id]
	if !ok {
		return entity.Post{}, entity.ErrPostNotFound
	}
	return p, nil
}

func (s *memoryStorage) GetByAuthorID(_ context.Context, authorID string) ([]entity.Post, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	posts := make([]entity.Post, 0)
	for _, p := range s.data {
		if p.AuthorID == authorID {
			posts = append(posts, p)
		}
	}
	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Created.Unix(), a.Created.Unix())
	})
	return posts, nil
}

func (s *memoryStorage) GetByCategory(_ context.Context, category string) ([]entity.Post, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	posts := make([]entity.Post, 0)
	for _, p := range s.data {
		if p.Category == category {
			posts = append(posts, p)
		}
	}
	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return posts, nil
}

func (s *memoryStorage) GetAll(_ context.Context) ([]entity.Post, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	posts := make([]entity.Post, 0, len(s.data))
	for _, p := range s.data {
		posts = append(posts, p)
	}
	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return posts, nil
}

func (s *memoryStorage) Close() error {
	return nil
}
