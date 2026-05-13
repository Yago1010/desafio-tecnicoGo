package auth

import (
	"testing"
	"time"
)

func TestIssueParse(t *testing.T) {
	iss := NewTokenIssuer("secret", time.Hour)
	tok, err := iss.Issue("user-1", "mail@test.com")
	if err != nil || tok == "" {
		t.Fatalf("issue: %v %q", err, tok)
	}
	cl, err := iss.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if cl.UserID != "user-1" || cl.Email != "mail@test.com" {
		t.Fatalf("claims %+v", cl)
	}
}

func TestParseInvalid(t *testing.T) {
	iss := NewTokenIssuer("secret", time.Hour)
	if _, err := iss.Parse("nope"); err != ErrInvalidToken {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}
