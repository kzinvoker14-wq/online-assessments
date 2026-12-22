package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

func TestStartSetsServerDeadline(t *testing.T) {
	e := newEnv()
	exam, _ := e.publishedExam(1)

	v, err := e.attempts.Start(context.Background(), student, exam.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := e.clock.Now().Add(30 * time.Minute)
	if !v.Attempt.DeadlineAt.Equal(want) {
		t.Fatalf("deadline %v, want %v", v.Attempt.DeadlineAt, want)
	}
	if v.Attempt.Status != domain.StatusInProgress {
		t.Fatalf("status %s", v.Attempt.Status)
	}
}

func TestCannotStartUnpublishedExam(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.exams.Create(ctx, teacher, ExamInput{Title: "Черновик", DurationMinutes: 10, MaxAttempts: 1})
	if _, err := e.attempts.Start(ctx, student, exam.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestSecondOpenAttemptIsRejected(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.publishedExam(3)
	if _, err := e.attempts.Start(ctx, student, exam.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.attempts.Start(ctx, student, exam.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

func TestAttemptLimit(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)
	if _, err := e.attempts.Submit(ctx, student, v.Attempt.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.attempts.Start(ctx, student, exam.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict (лимит), got %v", err)
	}
}

func TestSubmitGradesAnswers(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)

	if err := e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[0].ID, []int64{qs[0].Options[0].ID}); err != nil {
		t.Fatal(err)
	}
	if err := e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[1].ID, []int64{qs[1].Options[0].ID}); err != nil {
		t.Fatal(err)
	}

	res, err := e.attempts.Submit(ctx, student, v.Attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Attempt.Status != domain.StatusSubmitted || *res.Attempt.Score != 2 || *res.Attempt.MaxScore != 5 {
		t.Fatalf("got status=%s score=%d max=%d", res.Attempt.Status, *res.Attempt.Score, *res.Attempt.MaxScore)
	}

	if _, err := e.attempts.Submit(ctx, student, v.Attempt.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("повторная сдача: want ErrConflict, got %v", err)
	}
}

func TestAnswerOverwrite(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)
	q := qs[0]

	_ = e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, q.ID, []int64{q.Options[1].ID})
	_ = e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, q.ID, []int64{q.Options[0].ID})

	res, _ := e.attempts.Submit(ctx, student, v.Attempt.ID)
	if *res.Attempt.Score != 2 {
		t.Fatalf("засчитан должен быть последний ответ, score=%d", *res.Attempt.Score)
	}
}

func TestAnswerAfterDeadlineIsRejectedAndAttemptClosed(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)

	e.clock.Advance(31 * time.Minute)
	err := e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[0].ID, []int64{qs[0].Options[0].ID})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
	a := e.store.attempts[v.Attempt.ID]
	if a.Status != domain.StatusExpired || *a.Score != 0 {
		t.Fatalf("попытка должна закрыться как expired с 0 баллов, got %s", a.Status)
	}
}

func TestLazyExpiryOnRead(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)
	_ = e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[0].ID, []int64{qs[0].Options[0].ID})

	e.clock.Advance(time.Hour)
	got, err := e.attempts.Get(ctx, student, v.Attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Attempt.Status != domain.StatusExpired || *got.Attempt.Score != 2 {
		t.Fatalf("ответ, сохранённый до дедлайна, должен быть засчитан: status=%s", got.Attempt.Status)
	}
}

func TestExpiredOpenAttemptIsClosedOnNewStart(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.publishedExam(2)
	first, _ := e.attempts.Start(ctx, student, exam.ID)

	e.clock.Advance(2 * time.Hour)
	second, err := e.attempts.Start(ctx, student, exam.ID)
	if err != nil {
		t.Fatalf("вторая попытка должна стартовать после истечения первой: %v", err)
	}
	if e.store.attempts[first.Attempt.ID].Status != domain.StatusExpired {
		t.Fatal("первая попытка должна быть закрыта как expired")
	}
	if second.Attempt.ID == first.Attempt.ID {
		t.Fatal("ожидалась новая попытка")
	}
}

func TestSelectionValidation(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)
	var verr *domain.ValidationError

	err := e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[0].ID, []int64{qs[1].Options[0].ID})
	if !errors.As(err, &verr) {
		t.Fatalf("вариант из другого вопроса: want ValidationError, got %v", err)
	}
	err = e.attempts.SaveAnswer(ctx, student, v.Attempt.ID, qs[0].ID, []int64{qs[0].Options[0].ID, qs[0].Options[1].ID})
	if !errors.As(err, &verr) {
		t.Fatalf("два варианта в single: want ValidationError, got %v", err)
	}
}

func TestOtherStudentCannotSeeAttempt(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.publishedExam(1)
	v, _ := e.attempts.Start(ctx, student, exam.ID)

	other := domain.Principal{UserID: 201, Role: domain.RoleStudent}
	if _, err := e.attempts.Get(ctx, other, v.Attempt.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := e.attempts.Get(ctx, teacher, v.Attempt.ID); err != nil {
		t.Fatalf("автор экзамена должен видеть попытку: %v", err)
	}
}
