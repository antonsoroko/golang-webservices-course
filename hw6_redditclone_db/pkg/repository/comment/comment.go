package comment

import (
	"context"
	"errors"
	"io"
	"redditclone/pkg/entity"
	"redditclone/pkg/repository/comment/storage/memory"
	"redditclone/pkg/repository/comment/storage/mongodb"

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

type CommentStorage interface {
	Add(ctx context.Context, post *entity.Post, v *entity.Comment) error
	GetByID(ctx context.Context, post *entity.Post, commentID string) (entity.Comment, error)
	GetAll(ctx context.Context, post *entity.Post) ([]entity.Comment, error)
	Remove(ctx context.Context, post *entity.Post, commentID string) error
	RemoveAll(ctx context.Context, post *entity.Post) error
	io.Closer
}

func NewCommentStorage(cfg *Config) (CommentStorage, error) {
	switch cfg.StorageType {
	case StorageTypeMemory:
		return memory.NewMemoryStorage()
	case StorageTypeMongoDB:
		return mongodb.NewMongoStorage(cfg.MongoDB)
	default:
		return nil, errors.New("unknown storage type")
	}
}
