package memory

import (
	"context"
	"redditclone/pkg/entity"
	"sync"

	"github.com/google/uuid"
)

type memoryStorage struct {
	data  map[string]*commentContainer
	mutex sync.RWMutex
}

type commentContainer struct {
	sliceMutex sync.RWMutex
	Comments   []entity.Comment
}

// NewMemoryStorage создает новое хранилище данных в памяти.
func NewMemoryStorage() (*memoryStorage, error) {
	return &memoryStorage{
		data: make(map[string]*commentContainer),
	}, nil
}

func (s *memoryStorage) Close() error {
	return nil
}

func (s *memoryStorage) Add(ctx context.Context, post *entity.Post, c *entity.Comment) error {
	s.mutex.Lock()
	container, exists := s.data[post.ID]
	if !exists {
		container = &commentContainer{
			Comments: make([]entity.Comment, 0),
		}
		s.data[post.ID] = container
	}
	s.mutex.Unlock()

	c.ID = uuid.NewString()
	container.sliceMutex.Lock()
	container.Comments = append(container.Comments, *c)
	container.sliceMutex.Unlock()

	return nil
}

func (s *memoryStorage) GetAll(ctx context.Context, post *entity.Post) ([]entity.Comment, error) {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return nil, err
	}

	container.sliceMutex.RLock()
	defer container.sliceMutex.RUnlock()

	// return copy to avoid outside modification
	comments := make([]entity.Comment, len(container.Comments))
	copy(comments, container.Comments)
	return comments, nil
}

func (s *memoryStorage) getContainer(_ context.Context, post *entity.Post) (*commentContainer, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	container, ok := s.data[post.ID]
	if !ok {
		return nil, entity.ErrVoteNotFound
	}

	return container, nil
}

func (s *memoryStorage) GetByID(ctx context.Context, post *entity.Post, commentID string) (entity.Comment, error) {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return entity.Comment{}, err
	}

	container.sliceMutex.RLock()
	defer container.sliceMutex.RUnlock()

	for _, comment := range container.Comments {
		if comment.ID == commentID {
			return comment, nil
		}
	}
	return entity.Comment{}, entity.ErrVoteNotFound
}

func (s *memoryStorage) Remove(ctx context.Context, post *entity.Post, commentID string) error {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return err
	}

	container.sliceMutex.Lock()
	defer container.sliceMutex.Unlock()

	for i, comment := range container.Comments {
		if comment.ID == commentID {
			container.Comments = append(container.Comments[:i], container.Comments[i+1:]...)
			return nil
		}
	}

	return entity.ErrCommentNotFound
}

func (s *memoryStorage) RemoveAll(ctx context.Context, post *entity.Post) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, post.ID)
	return nil
}
