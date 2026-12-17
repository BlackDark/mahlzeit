package app

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func errCode(err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}
	return ""
}

// TestAPITokens covers the lifecycle of an agent token: shown once, stored
// as a hash, resolved to the account, ended by deletion, and bounded.
func TestAPITokens(t *testing.T) {
	a, owner := newTestApp(t, nil)
	ctx := context.Background()
	session := must(a.CreateSession(ctx, owner.ID, "password"))

	if _, err := a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "  "}); errCode(err) != "token.name_required" {
		t.Fatalf("blank name: %v", err)
	}
	tok := must(a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "Claude"}))
	if !strings.HasPrefix(tok.Token, APITokenPrefix) || len(tok.Token) < 40 {
		t.Fatalf("token %q", tok.Token)
	}
	var stored int
	if err := a.DB.QueryRow(`SELECT count(*) FROM api_tokens WHERE token_hash = ?`, tok.Token).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("secret stored in plain text: %d, %v", stored, err)
	}

	u := must(a.APITokenUser(ctx, tok.Token))
	if u.ID != owner.ID || u.EmployeeID != owner.EmployeeID {
		t.Fatalf("token resolves to %+v, want %+v", u, owner)
	}
	list := must(a.ListAPITokens(ctx, owner))
	if len(list) != 1 || list[0].Name != "Claude" || list[0].LastUsedAt == "" {
		t.Fatalf("list = %+v", list)
	}
	for _, bad := range []string{"", "mahlzeit_unknown", strings.TrimPrefix(tok.Token, APITokenPrefix)} {
		if _, err := a.APITokenUser(ctx, bad); err != ErrUnauthorized {
			t.Errorf("token %q: %v", bad, err)
		}
	}
	if err := a.DeleteAPIToken(ctx, owner, tok.ID+1); err != ErrNotFound {
		t.Fatalf("unknown delete: %v", err)
	}

	if err := a.DeleteAPIToken(ctx, owner, tok.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.APITokenUser(ctx, tok.Token); err != ErrUnauthorized {
		t.Errorf("deleted token: %v", err)
	}
	if next := must(a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "Next"})); next.ID <= tok.ID {
		t.Errorf("token ID %d reused (deleted was %d)", next.ID, tok.ID)
	}
	var audits int
	if err := a.DB.QueryRow(`SELECT count(*) FROM audit_log WHERE entity = 'api_token' AND entity_id = ?`, tok.ID).Scan(&audits); err != nil || audits != 2 {
		t.Errorf("audit events = %d, %v; want create and delete", audits, err)
	}

	for range maxAPITokens - 1 { // "Next" is the first
		must(a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "t"}))
	}
	if _, err := a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "one too many"}); errCode(err) != "token.limit" {
		t.Fatalf("limit: %v", err)
	}
}

// TestAPITokenNeedsLiveSession: a request admitted before a logout cannot
// leave a token behind once its session is gone; revoke-tokens clears all.
func TestAPITokenNeedsLiveSession(t *testing.T) {
	a, owner := newTestApp(t, nil)
	ctx := context.Background()
	session := must(a.CreateSession(ctx, owner.ID, "password"))
	if err := a.EndSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "late"}); err != ErrUnauthorized {
		t.Fatalf("ended session: %v", err)
	}
	must(a.CreateAPIToken(ctx, owner, must(a.CreateSession(ctx, owner.ID, "password")), APITokenInput{Name: "fresh"}))
	if n := must(a.RevokeAllAPITokens(ctx)); n != 1 {
		t.Fatalf("revoked %d, want 1", n)
	}
	if n := len(must(a.ListAPITokens(ctx, owner))); n != 0 {
		t.Fatalf("%d tokens after revoking all", n)
	}
	var sessions int
	if err := a.DB.QueryRow(`SELECT count(*) FROM sessions`).Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("%d sessions after revoking all, %v", sessions, err)
	}
}
