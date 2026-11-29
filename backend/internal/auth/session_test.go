package auth

import (
	"errors"
	"smart_budget/internal/testutil"
	"strings"
	"sync"
	"testing"
)

func TestRefreshRotationAndLogoutOwner(t *testing.T) {
	db := testutil.Database(t)
	_, err := db.Exec(t.Context(), "INSERT INTO app.users(id,email,password_hash) VALUES('a','a@example.test','unused')")
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(t.Context(), "INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES('session','a',$1,now()+interval '1 day')", Hash("original"))
	if err != nil {
		t.Fatal(err)
	}

	tokens, err := NewTokens(strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(db, tokens)
	if err != nil {
		t.Fatal(err)
	}

	var group sync.WaitGroup

	type rotationResult struct {
		session Session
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

	var current Session

	for result := range results {
		if result.err == nil {
			current = result.session
			successes++
		} else if errors.Is(result.err, ErrUnauthorized) {
			rejected++
		} else {
			t.Fatal(result.err)
		}
	}

	if successes != 1 || rejected != 1 {
		t.Fatalf("rotation successes=%d rejected=%d", successes, rejected)
	}

	if err := service.Logout(t.Context(), "", "original", "b"); !errors.Is(err, ErrAccountChanged) {
		t.Fatalf("wrong owner: %v", err)
	}

	if err := service.Logout(t.Context(), "", "original", "a"); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Refresh(t.Context(), current.Refresh); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("refresh after logout: %v", err)
	}

	if _, err := service.ActiveSession(t.Context(), "session", "a"); !errors.Is(err, ErrUnauthorized) {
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
