package session

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"redditclone/pkg/entity"
	"redditclone/pkg/repository/session/storage/memory"
	"redditclone/pkg/repository/session/storage/redis_database"
	"redditclone/pkg/repository/session/storage/sql_database"

	"github.com/redis/go-redis/v9"
)

const (
	StorageTypeMemory string = "mem"
	StorageTypeSQL    string = "sql"
	StorageTypeRedis  string = "redis"
)

type Config struct {
	StorageType string
	DB          *sql.DB
	RedisClient *redis.Client
}

type SessionStorage interface {
	Create(ctx context.Context, userID string, ipAddress string) (entity.Session, error)
	GetByID(ctx context.Context, id string) (entity.Session, error)
	GetAll(ctx context.Context) ([]entity.Session, error)
	Update(ctx context.Context, session entity.Session) error
	Remove(ctx context.Context, id string) error
	io.Closer
}

func NewSessionStorage(cfg *Config) (SessionStorage, error) {
	switch cfg.StorageType {
	case StorageTypeMemory:
		return memory.NewMemoryStorage()
	case StorageTypeSQL:
		return sql_database.NewSQLStorage(cfg.DB)
	case StorageTypeRedis:
		return redis_database.NewRedisStorage(cfg.RedisClient)
	default:
		return nil, errors.New("unknown storage type")
	}
}
