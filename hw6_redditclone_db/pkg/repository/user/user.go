package user

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"redditclone/pkg/entity"
	"redditclone/pkg/repository/user/storage/memory"
	"redditclone/pkg/repository/user/storage/sql_database"
)

const (
	StorageTypeMemory string = "mem"
	StorageTypeSQL    string = "sql"
)

type Config struct {
	StorageType string
	DB          *sql.DB
}

type UserStorage interface {
	Create(ctx context.Context, u *entity.User) error
	GetByID(ctx context.Context, id string) (entity.User, error)
	GetByName(ctx context.Context, name string) (entity.User, error)
	GetAll(ctx context.Context) ([]entity.User, error)
	Remove(ctx context.Context, id string) error
	io.Closer
}

func NewUserStorage(cfg *Config) (UserStorage, error) {
	switch cfg.StorageType {
	case StorageTypeMemory:
		return memory.NewMemoryStorage()
	case StorageTypeSQL:
		return sql_database.NewSQLStorage(cfg.DB)
	default:
		return nil, errors.New("unknown storage type")
	}
}

func GetAuthor(ctx context.Context, userRepo UserStorage, authorID string) (entity.Author, error) {
	user, err := userRepo.GetByID(ctx, authorID)
	if err != nil {
		return entity.Author{}, err
	}
	return entity.Author{Username: user.Username, AuthorID: user.ID}, nil
}
