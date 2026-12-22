package service

import (
	"context"
	"errors"
	"testing"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

func TestCreateExamRequiresTeacher(t *testing.T) {
	e := newEnv()
	_, err := e.exams.Create(context.Background(), student, ExamInput{Title: "x", DurationMinutes: 10, MaxAttempts: 1})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("want ErrForbidden, got %v", err)
	}
}

func TestForeignExamLooksLikeNotFound(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.exams.Create(ctx, teacher, ExamInput{Title: "Мой", DurationMinutes: 10, MaxAttempts: 1})

	if _, err := e.exams.Get(ctx, otherTeacher, exam.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("чужой преподаватель: want ErrNotFound, got %v", err)
	}
	if _, err := e.exams.Get(ctx, student, exam.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("студент и черновик: want ErrNotFound, got %v", err)
	}
}

func TestPublishWithoutQuestionsIsRejected(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.exams.Create(ctx, teacher, ExamInput{Title: "Пустой", DurationMinutes: 10, MaxAttempts: 1})

	_, err := e.exams.Publish(ctx, teacher, exam.ID)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

func TestPublishedExamIsFrozen(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, qs := e.publishedExam(1)

	if _, err := e.exams.Update(ctx, teacher, exam.ID, ExamInput{Title: "Новое", DurationMinutes: 5, MaxAttempts: 1}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("update: want ErrConflict, got %v", err)
	}
	if err := e.questions.Delete(ctx, teacher, qs[0].ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("delete question: want ErrConflict, got %v", err)
	}
}

func TestDeleteExamWithAttemptsIsRejected(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	exam, _ := e.publishedExam(1)
	if _, err := e.attempts.Start(ctx, student, exam.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.exams.Delete(ctx, teacher, exam.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

func TestStudentSeesOnlyPublished(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	_, _ = e.exams.Create(ctx, teacher, ExamInput{Title: "Черновик", DurationMinutes: 10, MaxAttempts: 1})
	published, _ := e.publishedExam(1)

	list, err := e.exams.List(ctx, student)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != published.ID {
		t.Fatalf("студент должен видеть только опубликованный экзамен, got %+v", list)
	}
}
