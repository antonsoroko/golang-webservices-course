package vote

import (
	"context"
	"errors"
	"io"
	"redditclone/pkg/entity"
	"redditclone/pkg/repository/vote/storage/memory"
	"redditclone/pkg/repository/vote/storage/mongodb"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	StorageTypeMemory  string = "mem"
	StorageTypeMongoDB string = "mongodb"
)

type Config struct {
	StorageType string
	MongoDB     *mongo.Database
}

type VoteStorage interface {
	Add(ctx context.Context, post *entity.Post, v entity.Vote) error
	GetAll(ctx context.Context, post *entity.Post) ([]entity.Vote, error)
	RemoveAll(ctx context.Context, post *entity.Post) error
	GetByAuthorID(ctx context.Context, post *entity.Post, authorID string) (entity.Vote, error)
	UpdateByAuthorID(ctx context.Context, post *entity.Post, authorID string, newVote entity.VoteValue) error
	RemoveByAuthorID(ctx context.Context, post *entity.Post, authorID string) error
	io.Closer
}

func NewVoteStorage(cfg *Config) (VoteStorage, error) {
	switch cfg.StorageType {
	case StorageTypeMemory:
		return memory.NewMemoryStorage()
	case StorageTypeMongoDB:
		return mongodb.NewMongoStorage(cfg.MongoDB)
	default:
		return nil, errors.New("unknown storage type")
	}
}
