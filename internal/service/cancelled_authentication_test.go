package service

import (
	"context"
	"testing"
)

func TestCancelledAuthenticationReturnsNoPrincipal(t *testing.T) {
	f := newServiceFixture(t)
	login, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(f.ctx)
	cancel()
	principal, err := f.services.Auth.Authenticate(ctx, login.Token)
	if err == nil || principal.UserID != "" {
		t.Fatalf("cancelled authentication returned principal=%+v error=%v", principal, err)
	}
}
