package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email" format:"email"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
}

type Session struct {
	Access    string
	Refresh   string
	ExpiresAt time.Time
}

type ActiveSession struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

type LoginResult struct {
	User    User
	Session Session
}

type Store interface {
	WithTransaction(context.Context, func(Transaction) error) error
	RegistrationAttempt(ctx context.Context, emailHash string, window time.Duration, maxAttempts int32) (int32, error)
	ActiveSession(ctx context.Context, id, userID string) (ActiveSession, error)
	Profile(ctx context.Context, id, userID string) (User, error)
}

type Transaction interface {
	CreateUser(ctx context.Context, id, email, passwordHash, timezone string) (User, error)
	Credentials(ctx context.Context, email string) (User, string, error)
	// LoginAttempts serializes login decisions for the email until the transaction ends.
	LoginAttempts(ctx context.Context, emailHash string, window time.Duration) (int32, error)
	LoginFailure(ctx context.Context, emailHash string, window time.Duration, maxAttempts int32) error
	CreateSession(ctx context.Context, session ActiveSession, refreshHash string) error
	RotateRefreshToken(ctx context.Context, oldHash, newHash string) (ActiveSession, error)
	SessionForLogout(ctx context.Context, refreshHash string) (ActiveSession, error)
	RevokeSession(ctx context.Context, id, userID string) error
}

type Service struct {
	store     Store
	tokens    *Tokens
	passwords Passwords
}

const (
	AttemptWindow = 15 * time.Minute
	attemptLimit  = 10
)

var ErrAccountChanged = errors.New("account_changed")

func NewService(store Store, tokens *Tokens, passwords Passwords) *Service {
	return &Service{store: store, tokens: tokens, passwords: passwords}
}

func (s *Service) ActiveSession(ctx context.Context, id, userID string) (ActiveSession, error) {
	return s.store.ActiveSession(ctx, id, userID)
}

func (s *Service) Identity(ctx context.Context, access string) (ActiveSession, error) {
	claims, err := s.tokens.Parse(access, time.Now())
	if err != nil {
		return ActiveSession{}, err
	}

	return s.ActiveSession(ctx, claims.SessionID, claims.Subject)
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (LoginResult, error) {
	if err := input.validate(); err != nil {
		return LoginResult{}, err
	}

	attempts, err := s.store.RegistrationAttempt(ctx, Hash(input.Email), AttemptWindow, attemptLimit+1)
	if err != nil {
		return LoginResult{}, err
	}

	if attempts > attemptLimit {
		return LoginResult{}, ErrTooManyAttempts
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return LoginResult{}, err
	}

	var result LoginResult

	err = s.store.WithTransaction(ctx, func(tx Transaction) error {
		user, err := tx.CreateUser(ctx, uuid.NewString(), input.Email, hash, input.Timezone)
		if err != nil {
			return err
		}

		session, err := s.newSession(ctx, tx, user.ID)
		if err != nil {
			return err
		}

		result = LoginResult{User: user, Session: session}

		return nil
	})
	if err != nil {
		return LoginResult{}, err
	}

	return result, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	if err := input.validate(); err != nil {
		return LoginResult{}, err
	}

	var result LoginResult

	invalidCredentials := false
	emailHash := Hash(input.Email)
	err := s.store.WithTransaction(ctx, func(tx Transaction) error {
		attempts, err := tx.LoginAttempts(ctx, emailHash, AttemptWindow)
		if err != nil {
			return err
		}

		if attempts >= attemptLimit {
			return ErrTooManyAttempts
		}

		user, hash, err := tx.Credentials(ctx, input.Email)
		if err != nil {
			return err
		}

		if !s.passwords.check(hash, input.Password) {
			invalidCredentials = true

			return tx.LoginFailure(ctx, emailHash, AttemptWindow, attemptLimit)
		}

		session, err := s.newSession(ctx, tx, user.ID)
		if err != nil {
			return err
		}

		result = LoginResult{User: user, Session: session}

		return nil
	})
	if err != nil {
		return LoginResult{}, err
	}

	if invalidCredentials {
		return LoginResult{}, ErrInvalidCredentials
	}

	return result, nil
}

func (s *Service) Refresh(ctx context.Context, refresh string) (Session, error) {
	if refresh == "" {
		return Session{}, ErrUnauthorized
	}

	replacement := rand.Text() + rand.Text()

	var result Session

	err := s.store.WithTransaction(ctx, func(tx Transaction) error {
		session, err := tx.RotateRefreshToken(ctx, Hash(refresh), Hash(replacement))
		if err != nil {
			return err
		}

		access, err := s.tokens.Issue(session.UserID, session.ID, time.Now())
		if err != nil {
			return err
		}

		result = Session{Access: access, Refresh: replacement, ExpiresAt: session.ExpiresAt}

		return nil
	})
	if err != nil {
		return Session{}, err
	}

	return result, nil
}

func (s *Service) Logout(ctx context.Context, access, refresh, expectedUser string) error {
	return s.store.WithTransaction(ctx, func(tx Transaction) error {
		claims, parseErr := s.tokens.Parse(access, time.Now())
		if expectedUser != "" && parseErr == nil && claims.Subject != expectedUser {
			return ErrAccountChanged
		}

		if refresh != "" {
			session, err := tx.SessionForLogout(ctx, Hash(refresh))
			if err != nil && !errors.Is(err, ErrUnauthorized) {
				return err
			}

			if err == nil {
				if expectedUser != "" && session.UserID != expectedUser {
					return ErrAccountChanged
				}

				if err := tx.RevokeSession(ctx, session.ID, session.UserID); err != nil {
					return err
				}
			}
		}

		if parseErr == nil {
			return tx.RevokeSession(ctx, claims.SessionID, claims.Subject)
		}

		return nil
	})
}

func (s *Service) UserID(ctx context.Context, access string) (string, error) {
	session, err := s.Identity(ctx, access)

	return session.UserID, err
}

func (s *Service) Me(ctx context.Context, access string) (User, error) {
	claims, err := s.tokens.Parse(access, time.Now())
	if err != nil {
		return User{}, err
	}

	return s.store.Profile(ctx, claims.SessionID, claims.Subject)
}

func (s *Service) newSession(ctx context.Context, tx Transaction, userID string) (Session, error) {
	now := time.Now().UTC()
	id := uuid.NewString()
	access, err := s.tokens.Issue(userID, id, now)
	if err != nil {
		return Session{}, err
	}

	session := Session{Access: access, Refresh: rand.Text() + rand.Text(), ExpiresAt: now.Add(RefreshTTL)}
	if err := tx.CreateSession(ctx, ActiveSession{ID: id, UserID: userID, ExpiresAt: session.ExpiresAt}, Hash(session.Refresh)); err != nil {
		return Session{}, err
	}

	return session, nil
}
