package entity

import "errors"

type Session struct {
	ID        string
	UserID    string `redis:"user_id"`
	IPAddress string `redis:"ip_address"`
}

var (
	ErrSessionNotFound = errors.New("session not found")
)
