package redis_database

import (
	"context"
	"errors"
	"log"
	"redditclone/pkg/entity"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type redisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) (*redisStorage, error) {
	if client == nil {
		return nil, errors.New("database connection is required for Redis storage")
	}
	return &redisStorage{client: client}, nil
}

func (repo *redisStorage) Create(ctx context.Context, userID string, ipAddress string) (entity.Session, error) {
	session := entity.Session{ID: uuid.NewString(), UserID: userID, IPAddress: ipAddress}
	result, err := repo.client.HSet(ctx, "session:"+session.ID, []string{"user_id", userID, "ip_address", ipAddress}).Result()
	if err != nil {
		log.Printf("Error inserting session %s: %v", session.ID, err)
		return entity.Session{}, err
	}
	log.Printf("HSet result: %d", result)
	return session, nil
}

func (repo *redisStorage) exists(ctx context.Context, id string) (bool, error) {
	result, err := repo.client.Exists(ctx, "session:"+id).Result()
	if err != nil {
		log.Printf("Error checking existence of session %s: %v", id, err)
		return false, err
	}
	if result == 0 {
		log.Printf("Session %s does not exist", id)
		return false, entity.ErrSessionNotFound
	}
	return true, nil
}

func (repo *redisStorage) GetByID(ctx context.Context, id string) (entity.Session, error) {
	exists, err := repo.exists(ctx, id)
	if err != nil {
		return entity.Session{}, err
	}
	if !exists {
		return entity.Session{}, entity.ErrSessionNotFound
	}

	session := entity.Session{}
	err = repo.client.HGetAll(ctx, "session:"+id).Scan(&session)
	if err != nil {
		log.Printf("Error querying session %s: %v", id, err)
		return entity.Session{}, err
	}
	session.ID = id // Set the ID
	return session, nil
}

func (repo *redisStorage) GetAll(ctx context.Context) ([]entity.Session, error) {
	items := []entity.Session{}
	keys, err := repo.client.Keys(ctx, "session:*").Result()
	if err != nil {
		log.Printf("Error querying sessions: %v", err)
		return nil, err
	}
	for _, key := range keys {
		session := entity.Session{}
		err = repo.client.Get(ctx, key).Scan(&session)
		if err != nil {
			log.Printf("Error scanning session %s: %v", key, err)
			continue
		}
		session.ID = key[len("session:"):] // Extract ID from key
		items = append(items, session)
	}
	return items, nil
}

func (repo *redisStorage) Update(ctx context.Context, session entity.Session) error {
	exists, err := repo.exists(ctx, session.ID)
	if err != nil {
		return err
	}
	if !exists {
		return entity.ErrSessionNotFound
	}

	result, err := repo.client.HSet(ctx, "session:"+session.ID, []string{"user_id", session.UserID, "ip_address", session.IPAddress}).Result()
	if err != nil {
		log.Printf("Error updating session %s: %v", session.ID, err)
		return err
	}
	log.Printf("HSet result: %d", result)
	return nil
}

func (repo *redisStorage) Remove(ctx context.Context, id string) error {
	result, err := repo.client.Del(ctx, id).Result()
	if err != nil {
		log.Printf("Error deleting session %s: %v", id, err)
		return err
	}
	log.Printf("Del result: %d", result)
	return nil
}

func (repo *redisStorage) Close() error {
	if repo.client != nil {
		return repo.client.Close()
	}
	return nil
}
