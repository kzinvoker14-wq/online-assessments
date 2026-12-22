package service

import "github.com/kzinvoker14-wq/online-assessment/internal/domain"

func GradeAnswer(q domain.Question, selected []int64) (bool, int) {
	correct := make(map[int64]bool)
	for _, o := range q.Options {
		if o.IsCorrect {
			correct[o.ID] = true
		}
	}
	chosen := make(map[int64]bool, len(selected))
	for _, id := range selected {
		chosen[id] = true
	}
	if len(chosen) != len(correct) {
		return false, 0
	}
	for id := range chosen {
		if !correct[id] {
			return false, 0
		}
	}
	return true, q.Points
}

func GradeAttempt(questions []domain.Question, answers []domain.Answer) (graded []domain.Answer, score, maxScore int) {
	byID := make(map[int64]domain.Question, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
		maxScore += q.Points
	}
	graded = make([]domain.Answer, 0, len(answers))
	for _, a := range answers {
		q, ok := byID[a.QuestionID]
		if !ok {
			continue
		}
		ok, pts := GradeAnswer(q, a.OptionIDs)
		a.IsCorrect = &ok
		a.PointsAwarded = &pts
		score += pts
		graded = append(graded, a)
	}
	return graded, score, maxScore
}
