package app

import (
	"context"
	"errors"
	"testing"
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
