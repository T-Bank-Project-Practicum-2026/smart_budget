package pgauth

import (
	"context"
	"errors"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/db/apidb"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	loginAttempt        = "login"
	registrationAttempt = "register"
	uniqueViolation     = "23505"
)

type Store struct {
	db      *pgxpool.Pool
	queries *apidb.Queries
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db, queries: apidb.New(db)}
}

type transaction struct {
	queries *apidb.Queries
}

func (s *Store) WithTransaction(ctx context.Context, work func(auth.Transaction) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := work(transaction{queries: s.queries.WithTx(tx)}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Store) RegistrationAttempt(ctx context.Context, emailHash string, window time.Duration, maxAttempts int32) (int32, error) {
	return s.queries.RecordAuthAttempt(ctx, apidb.RecordAuthAttemptParams{
		Kind: registrationAttempt, EmailHash: emailHash, WindowSeconds: int32(window / time.Second), MaxAttempts: maxAttempts,
	})
}

func (s *Store) ActiveSession(ctx context.Context, id, userID string) (auth.ActiveSession, error) {
	row, err := s.queries.GetActiveSession(ctx, apidb.GetActiveSessionParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ActiveSession{}, auth.ErrUnauthorized
	}

	return auth.ActiveSession{ID: row.ID, UserID: row.UserID, ExpiresAt: row.ExpiresAt}, err
}

func (s *Store) Profile(ctx context.Context, id, userID string) (auth.User, error) {
	row, err := s.queries.GetSessionProfile(ctx, apidb.GetSessionProfileParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrUnauthorized
	}

	return auth.User{ID: row.ID, Email: row.Email, Timezone: row.Timezone, CreatedAt: row.CreatedAt}, err
}

func (t transaction) CreateUser(ctx context.Context, id, email, passwordHash, timezone string) (auth.User, error) {
	row, err := t.queries.CreateUser(ctx, apidb.CreateUserParams{ID: id, Email: email, PasswordHash: passwordHash, Timezone: timezone})

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return auth.User{}, auth.ErrAccountExists
	}

	return auth.User{ID: row.ID, Email: row.Email, Timezone: row.Timezone, CreatedAt: row.CreatedAt}, err
}

func (t transaction) Credentials(ctx context.Context, email string) (auth.User, string, error) {
	row, err := t.queries.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, "", nil
	}

	return auth.User{ID: row.ID, Email: row.Email, Timezone: row.Timezone, CreatedAt: row.CreatedAt}, row.PasswordHash, err
}

func (t transaction) LoginAttempts(ctx context.Context, emailHash string, window time.Duration) (int32, error) {
	// Advisory lock синхронизирует экземпляры API без создания строки на успешном входе.
	if err := t.queries.LockLoginAttempts(ctx, emailHash); err != nil {
		return 0, err
	}

	return t.queries.CurrentAuthAttempts(ctx, apidb.CurrentAuthAttemptsParams{
		Kind: loginAttempt, EmailHash: emailHash, WindowSeconds: int32(window / time.Second),
	})
}

func (t transaction) LoginFailure(ctx context.Context, emailHash string, window time.Duration, maxAttempts int32) error {
	_, err := t.queries.RecordAuthAttempt(ctx, apidb.RecordAuthAttemptParams{
		Kind: loginAttempt, EmailHash: emailHash, WindowSeconds: int32(window / time.Second), MaxAttempts: maxAttempts,
	})

	return err
}

func (t transaction) CreateSession(ctx context.Context, session auth.ActiveSession, refreshHash string) error {
	return t.queries.CreateAuthSession(ctx, apidb.CreateAuthSessionParams{
		ID: session.ID, UserID: session.UserID, ExpiresAt: session.ExpiresAt, RefreshHash: refreshHash,
	})
}

func (t transaction) RotateRefreshToken(ctx context.Context, oldHash, newHash string) (auth.ActiveSession, error) {
	row, err := t.queries.RotateRefreshToken(ctx, apidb.RotateRefreshTokenParams{OldHash: oldHash, NewHash: newHash})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ActiveSession{}, auth.ErrUnauthorized
	}

	if err != nil {
		return auth.ActiveSession{}, err
	}

	if err := t.queries.RememberRotatedRefreshToken(ctx, apidb.RememberRotatedRefreshTokenParams{RefreshHash: oldHash, SessionID: row.ID}); err != nil {
		return auth.ActiveSession{}, err
	}

	return auth.ActiveSession{ID: row.ID, UserID: row.UserID, ExpiresAt: row.ExpiresAt}, nil
}

func (t transaction) SessionForLogout(ctx context.Context, refreshHash string) (auth.ActiveSession, error) {
	// Один снимок БД видит хеш либо в сессии, либо в истории ротаций.
	row, err := t.queries.FindSessionForLogout(ctx, refreshHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ActiveSession{}, auth.ErrUnauthorized
	}

	return auth.ActiveSession{ID: row.ID, UserID: row.UserID}, err
}

func (t transaction) RevokeSession(ctx context.Context, id, userID string) error {
	return t.queries.RevokeAuthSession(ctx, apidb.RevokeAuthSessionParams{ID: id, UserID: userID})
}
