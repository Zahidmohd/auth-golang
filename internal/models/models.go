package models

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// User represents a user row in the database.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Session represents a session row in the database.
type Session struct {
	ID        string
	UserID    string
	TokenHash string
	UserAgent sql.NullString
	IP        sql.NullString
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

// Store wraps a *sql.DB and provides methods to operate on users & sessions.
type Store struct {
	DB *sql.DB
}

// NewStore returns a new Store instance.
func NewStore(db *sql.DB) *Store {
	return &Store{DB: db}
}

// CreateUser inserts a user. Caller supplies id (uuid string) to keep DB-agnostic.
func (s *Store) CreateUser(ctx context.Context, id, email, passwordHash string) (*User, error) {
	now := time.Now().UTC()
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at) VALUES ($1,$2,$3,$4)`,
		id, email, passwordHash, now)
	if err != nil {
		return nil, err
	}
	return &User{ID: id, Email: email, PasswordHash: passwordHash, CreatedAt: now}, nil
}

// GetUserByEmail fetches a user by email.
func (s *Store) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	row := s.DB.QueryRowContext(ctx, `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`, email)
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &u, nil
}

// SaveSession stores a new session record. Caller should supply a UUID string for id.
func (s *Store) SaveSession(ctx context.Context, id, userID, tokenHash, ua, ip string, expiresAt time.Time) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, token_hash, user_agent, ip, expires_at, revoked, created_at)
         VALUES ($1,$2,$3,$4,$5,$6,0,$7)`,
		id, userID, tokenHash, nullableString(ua), nullableString(ip), expiresAt, time.Now().UTC())
	return err
}

// GetSessionByTokenHash returns a session matching token_hash.
func (s *Store) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	var ss Session
	var ua sql.NullString
	var ip sql.NullString
	var revokedInt int
	row := s.DB.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, user_agent, ip, expires_at, revoked, created_at
         FROM sessions WHERE token_hash = $1`, tokenHash)
	if err := row.Scan(&ss.ID, &ss.UserID, &ss.TokenHash, &ua, &ip, &ss.ExpiresAt, &revokedInt, &ss.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	ss.UserAgent = ua
	ss.IP = ip
	ss.Revoked = revokedInt != 0
	return &ss, nil
}

// RevokeSession sets revoked = 1 for the given token_hash.
func (s *Store) RevokeSession(ctx context.Context, tokenHash string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE sessions SET revoked = 1 WHERE token_hash = $1`, tokenHash)
	return err
}

// helper: convert empty string to sql.NullString
func nullableString(v string) sql.NullString {
	if v == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: v, Valid: true}
}

// convenience helpers (optional) to generate IDs if needed in handlers
func NewUUID() string {
	return uuid.NewString()
}
