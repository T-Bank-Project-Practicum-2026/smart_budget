package auth_test

import (
	"errors"
	pgauth "smart_budget/internal/adapters/postgres/auth"
	"smart_budget/internal/app/auth"
	"smart_budget/internal/testutil"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRefreshRotationAndLogoutOwner(t *testing.T) {
	db := testutil.Database(t)
	_, err := db.Exec(t.Context(), "INSERT INTO app.users(id,email,password_hash) VALUES('a','a@example.test','unused')")
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(t.Context(), "INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES('session','a',$1,now()+interval '1 day')", auth.Hash("original"))
	if err != nil {
		t.Fatal(err)
	}

	service := newAttemptTestService(t, db)

	var group sync.WaitGroup

	type rotationResult struct {
		session auth.Session
		err     error
	}

	results := make(chan rotationResult, 2)

	for range 2 {
		group.Go(func() {
			session, err := service.Refresh(t.Context(), "original")

			results <- rotationResult{session: session, err: err}
		})
	}

	group.Wait()
	close(results)
	successes, rejected := 0, 0

	var current auth.Session

	for result := range results {
		if result.err == nil {
			current = result.session
			successes++
		} else if errors.Is(result.err, auth.ErrUnauthorized) {
			rejected++
		} else {
			t.Fatal(result.err)
		}
	}

	if successes != 1 || rejected != 1 {
		t.Fatalf("rotation successes=%d rejected=%d", successes, rejected)
	}

	if err := service.Logout(t.Context(), "", "original", "b"); !errors.Is(err, auth.ErrAccountChanged) {
		t.Fatalf("wrong owner: %v", err)
	}

	if err := service.Logout(t.Context(), "", "original", "a"); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Refresh(t.Context(), current.Refresh); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("refresh after logout: %v", err)
	}

	if _, err := service.ActiveSession(t.Context(), "session", "a"); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("logout not effective: %v", err)
	}

	if _, err := db.Exec(t.Context(), "DELETE FROM app.auth_sessions WHERE id='session'"); err != nil {
		t.Fatal(err)
	}

	var remembered int

	if err := db.QueryRow(t.Context(), "SELECT count(*) FROM app.rotated_refresh_tokens").Scan(&remembered); err != nil || remembered != 0 {
		t.Fatalf("rotated hashes after session deletion: %d, %v", remembered, err)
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
