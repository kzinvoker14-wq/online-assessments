package service

import (
	"testing"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

func TestGradeAnswer(t *testing.T) {
	single := domain.Question{Points: 2, Kind: domain.KindSingle, Options: []domain.Option{
		{ID: 1, IsCorrect: true}, {ID: 2}, {ID: 3},
	}}
	multiple := domain.Question{Points: 3, Kind: domain.KindMultiple, Options: []domain.Option{
		{ID: 10, IsCorrect: true}, {ID: 11, IsCorrect: true}, {ID: 12},
	}}

	tests := []struct {
		name        string
		q           domain.Question
		selected    []int64
		wantCorrect bool
		wantPoints  int
	}{
		{"single верный", single, []int64{1}, true, 2},
		{"single неверный", single, []int64{2}, false, 0},
		{"multiple все верные", multiple, []int64{10, 11}, true, 3},
		{"multiple порядок не важен", multiple, []int64{11, 10}, true, 3},
		{"multiple частично - ноль", multiple, []int64{10}, false, 0},
		{"multiple лишний вариант - ноль", multiple, []int64{10, 11, 12}, false, 0},
		{"пустой выбор", multiple, nil, false, 0},
		{"повтор id не засчитывается как второй вариант", multiple, []int64{10, 10}, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, pts := GradeAnswer(tt.q, tt.selected)
			if ok != tt.wantCorrect || pts != tt.wantPoints {
				t.Fatalf("got (%v, %d), want (%v, %d)", ok, pts, tt.wantCorrect, tt.wantPoints)
			}
		})
	}
}

func TestGradeAttemptCountsUnansweredInMax(t *testing.T) {
	qs := []domain.Question{
		{ID: 1, Points: 2, Options: []domain.Option{{ID: 1, IsCorrect: true}, {ID: 2}}},
		{ID: 2, Points: 5, Options: []domain.Option{{ID: 3, IsCorrect: true}, {ID: 4}}},
	}
	answers := []domain.Answer{{QuestionID: 1, OptionIDs: []int64{1}}}

	graded, score, max := GradeAttempt(qs, answers)
	if score != 2 || max != 7 {
		t.Fatalf("score=%d max=%d, want 2 and 7", score, max)
	}
	if len(graded) != 1 || graded[0].IsCorrect == nil || !*graded[0].IsCorrect {
		t.Fatalf("ответ на первый вопрос должен быть отмечен верным: %+v", graded)
	}
}
