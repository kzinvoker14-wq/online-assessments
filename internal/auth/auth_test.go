package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

const secret = "test-secret-test-secret-test-secret"

func TestJWTRoundTrip(t *testing.T) {
	j := NewJWT(secret, time.Hour)
	token, _, err := j.Issue(&domain.User{ID: 42, Role: domain.RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	p, err := j.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != 42 || p.Role != domain.RoleStudent {
		t.Fatalf("got %+v", p)
	}
}

func TestJWTRejectsForeignSignatureAndExpired(t *testing.T) {
	token, _, _ := NewJWT("another-secret-another-secret-xx", time.Hour).Issue(&domain.User{ID: 1, Role: domain.RoleTeacher})
	if _, err := NewJWT(secret, time.Hour).Parse(token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("чужая подпись: want ErrUnauthorized, got %v", err)
	}

	expired, _, _ := NewJWT(secret, -time.Minute).Issue(&domain.User{ID: 1, Role: domain.RoleTeacher})
	if _, err := NewJWT(secret, time.Hour).Parse(expired); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("просроченный токен: want ErrUnauthorized, got %v", err)
	}
}

func TestJWTRejectsAlgNone(t *testing.T) {
	c := jwt.MapClaims{"sub": "1", "role": "teacher", "exp": time.Now().Add(time.Hour).Unix()}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodNone, c).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := NewJWT(secret, time.Hour).Parse(token); err == nil {
		t.Fatal("токен с alg=none принят")
	}
}

func TestPasswordHash(t *testing.T) {
	h := PBKDF2Hasher{Iterations: 1000}
	enc, err := h.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "pbkdf2-sha256$1000$") {
		t.Fatalf("неожиданный формат: %s", enc)
	}
	again, _ := h.Hash("password123")
	if enc == again {
		t.Fatal("соль должна делать хеши разными")
	}
	if ok, _ := h.Verify("password123", enc); !ok {
		t.Fatal("верный пароль не прошёл")
	}
	if ok, _ := h.Verify("password124", enc); ok {
		t.Fatal("неверный пароль прошёл")
	}
}
