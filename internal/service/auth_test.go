package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/auth"
	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type stubTokens struct{}

func (stubTokens) Issue(u *domain.User) (string, time.Time, error) {
	return "token-for-" + u.Email, time.Now().Add(time.Hour), nil
}

func newAuth() *AuthService {

	return NewAuthService(userRepo{newMemStore()}, auth.PBKDF2Hasher{Iterations: 1000}, stubTokens{})
}

func TestRegisterAndLogin(t *testing.T) {
	s := newAuth()
	ctx := context.Background()
	u, err := s.Register(ctx, RegisterInput{Email: " Student@Mail.KZ ", Password: "password123", FullName: "Студент", Role: domain.RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "student@mail.kz" {
		t.Fatalf("email должен нормализоваться, got %q", u.Email)
	}
	if u.PasswordHash == "password123" {
		t.Fatal("пароль хранится в открытом виде")
	}

	res, err := s.Login(ctx, "STUDENT@mail.kz", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if res.Token == "" {
		t.Fatal("пустой токен")
	}
}

func TestLoginErrorsAreIndistinguishable(t *testing.T) {
	s := newAuth()
	ctx := context.Background()
	_, _ = s.Register(ctx, RegisterInput{Email: "a@b.kz", Password: "password123", FullName: "A", Role: domain.RoleTeacher})

	_, errWrongPass := s.Login(ctx, "a@b.kz", "wrong-pass")
	_, errNoUser := s.Login(ctx, "nobody@b.kz", "password123")
	if !errors.Is(errWrongPass, domain.ErrUnauthorized) || !errors.Is(errNoUser, domain.ErrUnauthorized) {
		t.Fatalf("обе ошибки должны быть ErrUnauthorized: %v / %v", errWrongPass, errNoUser)
	}
}

func TestDuplicateEmail(t *testing.T) {
	s := newAuth()
	ctx := context.Background()
	in := RegisterInput{Email: "dup@b.kz", Password: "password123", FullName: "A", Role: domain.RoleTeacher}
	_, _ = s.Register(ctx, in)
	if _, err := s.Register(ctx, in); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
