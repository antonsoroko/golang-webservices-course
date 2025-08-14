package memory

import (
	"context"
	"redditclone/pkg/entity"
	"sync"
)

type memoryStorage struct {
	data  map[string]*voteContainer
	mutex sync.RWMutex
}

type voteContainer struct {
	sliceMutex sync.RWMutex
	Votes      []entity.Vote
}

// NewMemoryStorage создает новое хранилище данных в памяти.
func NewMemoryStorage() (*memoryStorage, error) {
	return &memoryStorage{
		data: make(map[string]*voteContainer),
	}, nil
}

func (s *memoryStorage) Close() error {
	return nil
}

func (s *memoryStorage) Add(ctx context.Context, post *entity.Post, v entity.Vote) error {
	s.mutex.Lock()
	container, exists := s.data[post.ID]
	if !exists {
		container = &voteContainer{
			Votes: make([]entity.Vote, 0),
		}
		s.data[post.ID] = container
	}
	s.mutex.Unlock()

	container.sliceMutex.Lock()
	container.Votes = append(container.Votes, v)
	container.sliceMutex.Unlock()

	return nil
}

func (s *memoryStorage) GetAll(ctx context.Context, post *entity.Post) ([]entity.Vote, error) {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return nil, err
	}

	container.sliceMutex.RLock()
	defer container.sliceMutex.RUnlock()

	// return copy to avoid outside modification
	votes := make([]entity.Vote, len(container.Votes))
	copy(votes, container.Votes)
	return votes, nil
}

func (s *memoryStorage) getContainer(_ context.Context, post *entity.Post) (*voteContainer, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	container, ok := s.data[post.ID]
	if !ok {
		return nil, entity.ErrVoteNotFound
	}

	return container, nil
}

func (s *memoryStorage) GetByAuthorID(ctx context.Context, post *entity.Post, authorID string) (entity.Vote, error) {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return entity.Vote{}, err
	}

	container.sliceMutex.RLock()
	defer container.sliceMutex.RUnlock()

	for _, vote := range container.Votes {
		if vote.AuthorID == authorID {
			return vote, nil
		}
	}
	return entity.Vote{}, entity.ErrVoteNotFound
}

func (s *memoryStorage) UpdateByAuthorID(ctx context.Context, post *entity.Post, authorID string, newVote entity.VoteValue) error {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return err
	}

	container.sliceMutex.Lock()
	defer container.sliceMutex.Unlock()

	for i, vote := range container.Votes {
		if vote.AuthorID == authorID {
			container.Votes[i].Vote = newVote
			return nil
		}
	}
	return entity.ErrVoteNotFound
}
func (s *memoryStorage) RemoveByAuthorID(ctx context.Context, post *entity.Post, authorID string) error {
	container, err := s.getContainer(ctx, post)
	if err != nil {
		return err
	}

	container.sliceMutex.Lock()
	defer container.sliceMutex.Unlock()

	for i, vote := range container.Votes {
		if vote.AuthorID == authorID {
			container.Votes = append(container.Votes[:i], container.Votes[i+1:]...)
			return nil
		}
	}

	return entity.ErrVoteNotFound
}
func (s *memoryStorage) RemoveAll(ctx context.Context, post *entity.Post) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, post.ID)
	return nil
}
