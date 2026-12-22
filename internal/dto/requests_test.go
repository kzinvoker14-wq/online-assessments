package dto

import (
	"errors"
	"testing"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var v *domain.ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("want ValidationError, got %v", err)
	}
	return v.Fields
}

func TestQuestionRequestValidation(t *testing.T) {
	ok := QuestionRequest{Text: "Вопрос", Kind: "single", Points: 1,
		Options: []OptionRequest{{Text: "a", IsCorrect: true}, {Text: "b"}}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("корректный вопрос отклонён: %v", err)
	}

	twoCorrect := ok
	twoCorrect.Options = []OptionRequest{{Text: "a", IsCorrect: true}, {Text: "b", IsCorrect: true}}
	if f := fieldsOf(t, twoCorrect.Validate()); f["options"] == "" {
		t.Fatal("single с двумя правильными должен быть отклонён")
	}

	noCorrect := ok
	noCorrect.Kind = "multiple"
	noCorrect.Options = []OptionRequest{{Text: "a"}, {Text: "b"}}
	if f := fieldsOf(t, noCorrect.Validate()); f["options"] == "" {
		t.Fatal("вопрос без правильного варианта должен быть отклонён")
	}

	bad := QuestionRequest{Kind: "essay", Points: 0}
	f := fieldsOf(t, bad.Validate())
	for _, field := range []string{"text", "kind", "points", "options"} {
		if f[field] == "" {
			t.Errorf("ожидалась ошибка в поле %s", field)
		}
	}
}

func TestExamRequestValidation(t *testing.T) {
	zero := 0
	f := fieldsOf(t, ExamRequest{Title: "ab", DurationMinutes: 0, MaxAttempts: &zero}.Validate())
	for _, field := range []string{"title", "durationMinutes", "maxAttempts"} {
		if f[field] == "" {
			t.Errorf("ожидалась ошибка в поле %s", field)
		}
	}
	if in := (ExamRequest{Title: "Экзамен", DurationMinutes: 20}).ToInput(); in.MaxAttempts != 1 {
		t.Fatalf("maxAttempts по умолчанию 1, got %d", in.MaxAttempts)
	}
}

func TestRegisterRequestValidation(t *testing.T) {
	f := fieldsOf(t, RegisterRequest{Email: "not-an-email", Password: "123", FullName: "A", Role: "admin"}.Validate())
	for _, field := range []string{"email", "password", "fullName", "role"} {
		if f[field] == "" {
			t.Errorf("ожидалась ошибка в поле %s", field)
		}
	}
}
