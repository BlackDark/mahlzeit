package app

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestChangePasswordEndsTheOtherSessions(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	current := must(a.CreateSession(ctx, u.ID, "password"))
	other := must(a.CreateSession(ctx, u.ID, "password"))

	var ae *Error
	if err := a.ChangePassword(ctx, u, current, "not the password", "a new long password"); !errors.As(err, &ae) || ae.Code != "password.wrong" {
		t.Fatalf("wrong password: %v", err)
	}
	must(a.SessionUser(ctx, other))

	if err := a.ChangePassword(ctx, u, current, "a-long-password", "a new long password"); err != nil {
		t.Fatal(err)
	}
	must(a.SessionUser(ctx, current))
	if _, err := a.SessionUser(ctx, other); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("other session after the change: %v", err)
	}
}

func TestChangePasswordNeedsALiveSession(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	session := must(a.CreateSession(ctx, u.ID, "password"))
	if err := a.EndSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	if err := a.ChangePassword(ctx, u, session, "a-long-password", "a new long password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("change with an ended session: %v", err)
	}
	if _, _, err := a.PasswordLogin(ctx, u.Username, "a-long-password", "test"); err != nil {
		t.Fatalf("the password changed anyway: %v", err)
	}
}

func TestLoginOverlappingAPasswordChangeGetsNoSession(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	session := must(a.CreateSession(ctx, u.ID, "password"))
	clock, reads := a.now, 0
	a.now = func() time.Time {
		if reads++; reads == 2 { // the login has checked the password and starts the session
			if err := a.ChangePassword(ctx, u, session, "a-long-password", "a new long password"); err != nil {
				t.Fatal(err)
			}
		}
		return clock()
	}
	if _, _, err := a.PasswordLogin(ctx, u.Username, "a-long-password", "test"); !errors.Is(err, errLoginInvalid) {
		t.Fatalf("login with the replaced password: %v", err)
	}
	if sessionCount(t, a) != 1 {
		t.Fatalf("want only the session that changed the password")
	}
}

func TestChangePasswordNeedsAnUnexpiredSession(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	session := must(a.CreateSession(ctx, u.ID, "password"))
	other := must(a.CreateSession(ctx, u.ID, "password"))
	if _, err := a.DB.Exec(`UPDATE sessions SET expires_at = '2000-01-01T00:00:00Z' WHERE token_hash = ?`, tokenHash(session)); err != nil {
		t.Fatal(err)
	}
	if err := a.ChangePassword(ctx, u, session, "a-long-password", "a new long password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("change with an expired session: %v", err)
	}
	must(a.SessionUser(ctx, other))
}

func sessionCount(t *testing.T, a *App) (n int) {
	t.Helper()
	if err := a.DB.QueryRow(`SELECT count(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
