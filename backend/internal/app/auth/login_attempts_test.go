package auth_test

import (
	"errors"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/testutil"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	attemptLimit        = 10
	loginAttemptKind    = "login"
	registerAttemptKind = "register"
)

func TestLoginCountsOnlyInvalidCredentials(t *testing.T) {
	db := testutil.Database(t)
	service := newAttemptTestService(t, db)
	input := auth.LoginInput{Email: "person@example.test", Password: "password-correct"}
	registered, err := service.Register(t.Context(), auth.RegisterInput{LoginInput: input})
	if err != nil {
		t.Fatal(err)
	}

	active, err := service.Identity(t.Context(), registered.Session.Access)
	if err != nil {
		t.Fatal(err)
	}

	const version4 = 4

	for _, publicID := range []string{registered.User.ID, active.ID} {
		parsed, err := uuid.Parse(publicID)
		if err != nil || parsed.Version() != version4 || parsed.String() != publicID {
			t.Fatalf("expected public UUIDv4: %q", publicID)
		}
	}

	password, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(t.Context(), "UPDATE app.users SET password_hash=$1 WHERE email=$2", string(password), input.Email); err != nil {
		t.Fatal(err)
	}

	for range attemptLimit + 1 {
		login, err := service.Login(t.Context(), input)
		if err != nil {
			t.Fatal(err)
		}

		if err := service.Logout(t.Context(), login.Session.Access, login.Session.Refresh, login.User.ID); err != nil {
			t.Fatal(err)
		}
	}

	if attempts := storedAttempts(t, db, loginAttemptKind, input.Email); attempts != 0 {
		t.Fatalf("successful logins counted: %d", attempts)
	}

	wrong := auth.LoginInput{Email: "  PERSON@EXAMPLE.TEST  ", Password: "password-wrong"}

	for i := range attemptLimit {
		if _, err := service.Login(t.Context(), wrong); !errors.Is(err, auth.ErrInvalidCredentials) {
			t.Fatalf("invalid credentials attempt %d: %v", i+1, err)
		}

		if i == 0 {
			if _, err := service.Login(t.Context(), input); err != nil {
				t.Fatalf("login with some failures: %v", err)
			}
		}
	}

	if _, err := service.Login(t.Context(), input); !errors.Is(err, auth.ErrTooManyAttempts) {
		t.Fatalf("correct password after reaching the limit: %v", err)
	}

	if _, err := service.Register(t.Context(), auth.RegisterInput{LoginInput: input}); !errors.Is(err, auth.ErrAccountExists) {
		t.Fatalf("login failures affected registration: %v", err)
	}

	if _, err := db.Exec(t.Context(), "UPDATE app.auth_attempts SET window_start=now()-$1::integer*interval '1 second' WHERE kind=$2", int32(auth.AttemptWindow/time.Second), loginAttemptKind); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Login(t.Context(), input); err != nil {
		t.Fatalf("login after the window: %v", err)
	}

	if _, err := service.Login(t.Context(), wrong); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("first invalid credentials in a new window: %v", err)
	}

	if attempts := storedAttempts(t, db, loginAttemptKind, input.Email); attempts != 1 {
		t.Fatalf("failure count in a new window: %d", attempts)
	}
}

func TestConcurrentLoginAttemptsShareLimit(t *testing.T) {
	db := testutil.Database(t)
	services := []*auth.Service{newAttemptTestService(t, db), newAttemptTestService(t, db)}
	input := auth.LoginInput{Email: "unknown@example.test", Password: "unknown-password"}
	if _, err := db.Exec(t.Context(), "INSERT INTO app.auth_attempts(kind,email_hash,attempts) VALUES($1,$2,$3)", registerAttemptKind, auth.Hash(input.Email), attemptLimit+1); err != nil {
		t.Fatal(err)
	}

	const concurrentAttempts = attemptLimit + 4

	results := make(chan error, concurrentAttempts)

	var group sync.WaitGroup

	for i := range concurrentAttempts {
		group.Go(func() {
			_, err := services[i%len(services)].Login(t.Context(), input)

			results <- err
		})
	}

	group.Wait()
	close(results)

	invalid := 0

	for err := range results {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			invalid++

		case errors.Is(err, auth.ErrTooManyAttempts):

		default:
			t.Fatalf("unexpected attempt result: %v", err)
		}
	}

	if attempts := storedAttempts(t, db, loginAttemptKind, input.Email); invalid != attemptLimit || attempts != attemptLimit {
		t.Fatalf("invalid credentials=%d, failure count=%d", invalid, attempts)
	}
}

func newAttemptTestService(t *testing.T, db *pgxpool.Pool) *auth.Service {
	t.Helper()

	tokens, err := auth.NewTokens(strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	passwords, err := auth.NewPasswords()
	if err != nil {
		t.Fatal(err)
	}

	return auth.NewService(pgauth.New(db), tokens, passwords)
}

func storedAttempts(t *testing.T, db *pgxpool.Pool, kind, email string) int {
	t.Helper()

	var attempts int

	if err := db.QueryRow(t.Context(), "SELECT COALESCE((SELECT attempts FROM app.auth_attempts WHERE kind=$1 AND email_hash=$2),0)", kind, auth.Hash(email)).Scan(&attempts); err != nil {
		t.Fatal(err)
	}

	return attempts
}
