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

func (repo *sqlStorage) Create(ctx context.Context, userID string, ipAddress string) (entity.Session, error) {
	session := entity.Session{ID: uuid.NewString(), UserID: userID, IPAddress: ipAddress}
	result, err := repo.DB.ExecContext(ctx,
		"INSERT INTO sessions (id, user_id, ip_address) VALUES ($1, $2, $3)",
		session.ID,
		session.UserID,
		session.IPAddress,
	)
	if err != nil {
		log.Printf("Error inserting session %s: %v", session.ID, err)
		return entity.Session{}, err
	}
	//lastInsertId, _ := result.LastInsertId()
	rowsAffected, _ := result.RowsAffected()
	// log.Printf("LastInsertId: %d, RowsAffected: %d", lastInsertId, rowsAffected)
	log.Printf("RowsAffected: %d", rowsAffected)
	return session, nil
}

func (repo *sqlStorage) GetByID(ctx context.Context, id string) (entity.Session, error) {
	session := entity.Session{}
	// QueryRow сам закрывает коннект
	err := repo.DB.
		QueryRowContext(ctx, "SELECT id, user_id, ip_address FROM sessions WHERE id = $1", id).
		Scan(&session.ID, &session.UserID, &session.IPAddress)
	if err != nil {
		if err == sql.ErrNoRows {
			err = entity.ErrSessionNotFound
		}
		log.Printf("Error querying session %s: %v", id, err)
		return entity.Session{}, err
	}
	return session, nil
}

func (repo *sqlStorage) GetAll(ctx context.Context) ([]entity.Session, error) {
	items := []entity.Session{}
	rows, err := repo.DB.QueryContext(ctx, "SELECT id, user_id, ip_address FROM sessions")
	if err != nil {
		log.Printf("Error querying sessions: %v", err)
		return nil, err
	}
	defer rows.Close() // надо закрывать соединение, иначе будет течь
	for rows.Next() {
		session := entity.Session{}
		err = rows.Scan(&session.ID, &session.UserID, &session.IPAddress)
		if err != nil {
			log.Printf("Error scanning session %s: %v", session.ID, err)
			return nil, err
		}
		items = append(items, session)
	}
	return items, nil
}

func (repo *sqlStorage) Update(ctx context.Context, session entity.Session) error {
	result, err := repo.DB.ExecContext(ctx,
		"UPDATE sessions SET"+
			"user_id = $1"+
			",ip_address = $2"+
			"WHERE id = $3",
		session.UserID,
		session.IPAddress,
		session.ID,
	)
	if err == sql.ErrNoRows {
		log.Printf("Error updating session %s: %v", session.ID, entity.ErrSessionNotFound)
		return entity.ErrSessionNotFound
	} else if err != nil {
		log.Printf("Error updating session %s: %v", session.ID, err)
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	log.Printf("RowsAffected: %d", rowsAffected)
	return nil
}

func (repo *sqlStorage) Remove(ctx context.Context, id string) error {
	result, err := repo.DB.ExecContext(ctx,
		"DELETE FROM sessions WHERE id = $1",
		id,
	)
	if err != nil {
		log.Printf("Error deleting session %s: %v", id, err)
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
