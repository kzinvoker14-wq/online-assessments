package repository

import (
	"context"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type ExamRepository interface {
	Create(ctx context.Context, e *domain.Exam) error
	GetByID(ctx context.Context, id int64) (*domain.Exam, error)
	ListByAuthor(ctx context.Context, authorID int64) ([]domain.Exam, error)
	ListPublished(ctx context.Context) ([]domain.Exam, error)
	Update(ctx context.Context, e *domain.Exam) error
	Delete(ctx context.Context, id int64) error
}

type QuestionRepository interface {
	Create(ctx context.Context, q *domain.Question) error
	GetByID(ctx context.Context, id int64) (*domain.Question, error)
	ListByExam(ctx context.Context, examID int64) ([]domain.Question, error)
	CountByExam(ctx context.Context, examID int64) (int, error)

	Update(ctx context.Context, q *domain.Question) error
	Delete(ctx context.Context, id int64) error
}

type AttemptRepository interface {
	Create(ctx context.Context, a *domain.Attempt) error
	GetByID(ctx context.Context, id int64) (*domain.Attempt, error)

	GetForUpdate(ctx context.Context, id int64) (*domain.Attempt, error)

	FindOpen(ctx context.Context, examID, studentID int64) (*domain.Attempt, error)
	CountByStudent(ctx context.Context, examID, studentID int64) (int, error)
	CountByExam(ctx context.Context, examID int64) (int, error)
	Finish(ctx context.Context, a *domain.Attempt) error
	ListResults(ctx context.Context, examID int64) ([]domain.AttemptResult, error)
}

type AnswerRepository interface {
	Upsert(ctx context.Context, a *domain.Answer) error
	ListByAttempt(ctx context.Context, attemptID int64) ([]domain.Answer, error)
	SaveGrades(ctx context.Context, answers []domain.Answer) error
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
