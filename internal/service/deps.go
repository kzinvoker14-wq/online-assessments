package service

import (
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) (bool, error)
}

type TokenIssuer interface {
	Issue(u *domain.User) (token string, expiresAt time.Time, err error)
}

func requireTeacher(p domain.Principal) error {
	if p.Role != domain.RoleTeacher {
		return domain.ErrForbidden
	}
	return nil
}

func requireStudent(p domain.Principal) error {
	if p.Role != domain.RoleStudent {
		return domain.ErrForbidden
	}
	return nil
}
