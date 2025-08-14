package sql_database

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"redditclone/pkg/entity"

	"github.com/google/uuid"
)

type sqlStorage struct {
	DB *sql.DB
}

func NewSQLStorage(db *sql.DB) (*sqlStorage, error) {
	if db == nil {
		return nil, errors.New("database connection is required for SQL storage")
	}
	return &sqlStorage{DB: db}, nil
}

func (repo *sqlStorage) Create(ctx context.Context, user *entity.User) error {
	user.ID = uuid.NewString()
	result, err := repo.DB.ExecContext(ctx,
		"INSERT INTO users (id, username, password) VALUES ($1, $2, $3)",
		user.ID,
		user.Username,
		user.Password,
	)
	if err != nil {
		log.Printf("Error inserting user %s: %v", user.ID, err)
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	log.Printf("RowsAffected: %d", rowsAffected)
	return nil
}

func (repo *sqlStorage) GetByID(ctx context.Context, id string) (entity.User, error) {
	user := entity.User{}
	// QueryRow сам закрывает коннект
	err := repo.DB.
		QueryRowContext(ctx, "SELECT id, username, password FROM users WHERE id = $1", id).
		Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			err = entity.ErrUserNotFound
		}
		log.Printf("Error querying user %s: %v", id, err)
		return entity.User{}, err
	}
	return user, nil
}

func (repo *sqlStorage) GetByName(ctx context.Context, name string) (entity.User, error) {
	user := entity.User{}
	// QueryRow сам закрывает коннект
	err := repo.DB.
		QueryRowContext(ctx, "SELECT id, username, password FROM users WHERE username = $1", name).
		Scan(&user.ID, &user.Username, &user.Password)
	if err == sql.ErrNoRows {
		log.Printf("Error querying user %s: %v", name, entity.ErrUserNotFound)
		return entity.User{}, entity.ErrUserNotFound
	} else if err != nil {
		log.Printf("Error querying user %s: %v", name, err)
		return entity.User{}, err
	}
	return user, nil
}

func (repo *sqlStorage) GetAll(ctx context.Context) ([]entity.User, error) {
	users := []entity.User{}
	rows, err := repo.DB.QueryContext(ctx, "SELECT id, username, password FROM users")
	if err != nil {
		log.Printf("Error querying users: %v", err)
		return nil, err
	}
	defer rows.Close() // надо закрывать соединение, иначе будет течь
	for rows.Next() {
		user := entity.User{}
		err = rows.Scan(&user.ID, &user.Username, &user.Password)
		if err != nil {
			log.Printf("Error scanning user %s: %v", user.ID, err)
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (repo *sqlStorage) Update(ctx context.Context, user entity.User) error {
	result, err := repo.DB.ExecContext(ctx,
		"UPDATE users SET"+
			"password = $1"+
			"WHERE id = $2",
		user.Password,
		user.ID,
	)
	if err == sql.ErrNoRows {
		log.Printf("Error updating user %s: %v", user.ID, entity.ErrUserNotFound)
		return entity.ErrUserNotFound
	} else if err != nil {
		log.Printf("Error updating user %s: %v", user.ID, err)
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	log.Printf("RowsAffected: %d", rowsAffected)
	return nil
}

func (repo *sqlStorage) Remove(ctx context.Context, id string) error {
	result, err := repo.DB.ExecContext(ctx,
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		log.Printf("Error deleting user %s: %v", id, err)
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	log.Printf("RowsAffected: %d", rowsAffected)
	return nil
}

func (repo *sqlStorage) Close() error {
	if repo.DB != nil {
		return repo.DB.Close()
	}
	return nil
}
