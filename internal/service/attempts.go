package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/repository"
)

type AttemptService struct {
	tx        repository.TxManager
	exams     repository.ExamRepository
	questions repository.QuestionRepository
	attempts  repository.AttemptRepository
	answers   repository.AnswerRepository
	clock     Clock
}

func NewAttemptService(tx repository.TxManager, exams repository.ExamRepository,
	questions repository.QuestionRepository, attempts repository.AttemptRepository,
	answers repository.AnswerRepository, clock Clock) *AttemptService {
	return &AttemptService{tx: tx, exams: exams, questions: questions, attempts: attempts, answers: answers, clock: clock}
}

type AttemptView struct {
	Attempt   domain.Attempt
	Exam      domain.Exam
	Questions []domain.Question
	Answers   []domain.Answer
}

func (s *AttemptService) Start(ctx context.Context, p domain.Principal, examID int64) (*AttemptView, error) {
	if err := requireStudent(p); err != nil {
		return nil, err
	}
	var view *AttemptView
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		exam, err := s.exams.GetByID(ctx, examID)
		if err != nil {
			return err
		}
		if !exam.IsPublished {
			return domain.ErrNotFound
		}
		now := s.clock.Now()

		open, err := s.attempts.FindOpen(ctx, examID, p.UserID)
		if err != nil {
			return err
		}
		if open != nil {
			if now.Before(open.DeadlineAt) {
				return domain.Rule(fmt.Sprintf("уже есть незавершённая попытка #%d", open.ID))
			}

			if err := s.finish(ctx, open, domain.StatusExpired); err != nil {
				return err
			}
		}

		used, err := s.attempts.CountByStudent(ctx, examID, p.UserID)
		if err != nil {
			return err
		}
		if used >= exam.MaxAttempts {
			return domain.Rule(fmt.Sprintf("лимит попыток исчерпан (%d из %d)", used, exam.MaxAttempts))
		}

		a := &domain.Attempt{
			ExamID:     examID,
			StudentID:  p.UserID,
			Status:     domain.StatusInProgress,
			StartedAt:  now,
			DeadlineAt: now.Add(time.Duration(exam.DurationMinutes) * time.Minute),
		}
		if err := s.attempts.Create(ctx, a); err != nil {
			if errors.Is(err, domain.ErrConflict) {

				return domain.Rule("уже есть незавершённая попытка")
			}
			return err
		}
		qs, err := s.questions.ListByExam(ctx, examID)
		if err != nil {
			return err
		}
		view = &AttemptView{Attempt: *a, Exam: *exam, Questions: qs, Answers: []domain.Answer{}}
		return nil
	})
	return view, err
}

func (s *AttemptService) Get(ctx context.Context, p domain.Principal, id int64) (*AttemptView, error) {
	var view *AttemptView
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		a, err := s.attempts.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}
		exam, err := s.exams.GetByID(ctx, a.ExamID)
		if err != nil {
			return err
		}
		if !canView(p, a, exam) {
			return domain.ErrNotFound
		}
		if a.Status == domain.StatusInProgress && !s.clock.Now().Before(a.DeadlineAt) {
			if err := s.finish(ctx, a, domain.StatusExpired); err != nil {
				return err
			}
		}
		qs, err := s.questions.ListByExam(ctx, a.ExamID)
		if err != nil {
			return err
		}
		ans, err := s.answers.ListByAttempt(ctx, a.ID)
		if err != nil {
			return err
		}
		view = &AttemptView{Attempt: *a, Exam: *exam, Questions: qs, Answers: ans}
		return nil
	})
	return view, err
}

func (s *AttemptService) SaveAnswer(ctx context.Context, p domain.Principal, attemptID, questionID int64, optionIDs []int64) error {
	if err := requireStudent(p); err != nil {
		return err
	}
	var expired bool
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		a, err := s.ownOpenAttempt(ctx, p, attemptID)
		if err != nil {
			return err
		}
		if !s.clock.Now().Before(a.DeadlineAt) {
			expired = true
			return s.finish(ctx, a, domain.StatusExpired)
		}

		q, err := s.questions.GetByID(ctx, questionID)
		if err != nil {
			return err
		}
		if q.ExamID != a.ExamID {
			return domain.ErrNotFound
		}
		ids, err := checkSelection(q, optionIDs)
		if err != nil {
			return err
		}
		return s.answers.Upsert(ctx, &domain.Answer{AttemptID: a.ID, QuestionID: q.ID, OptionIDs: ids})
	})
	if err != nil {
		return err
	}
	if expired {

		return domain.Rule("время попытки истекло, ответ не принят")
	}
	return nil
}

func (s *AttemptService) Submit(ctx context.Context, p domain.Principal, attemptID int64) (*AttemptView, error) {
	if err := requireStudent(p); err != nil {
		return nil, err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		a, err := s.ownOpenAttempt(ctx, p, attemptID)
		if err != nil {
			return err
		}
		status := domain.StatusSubmitted
		if !s.clock.Now().Before(a.DeadlineAt) {
			status = domain.StatusExpired
		}
		return s.finish(ctx, a, status)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, p, attemptID)
}

func (s *AttemptService) Results(ctx context.Context, p domain.Principal, examID int64) ([]domain.AttemptResult, error) {
	if err := requireTeacher(p); err != nil {
		return nil, err
	}
	exam, err := s.exams.GetByID(ctx, examID)
	if err != nil {
		return nil, err
	}
	if exam.AuthorID != p.UserID {
		return nil, domain.ErrNotFound
	}
	return s.attempts.ListResults(ctx, examID)
}

func (s *AttemptService) ownOpenAttempt(ctx context.Context, p domain.Principal, id int64) (*domain.Attempt, error) {
	a, err := s.attempts.GetForUpdate(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.StudentID != p.UserID {
		return nil, domain.ErrNotFound
	}
	if a.Status != domain.StatusInProgress {
		return nil, domain.Rule("попытка уже завершена")
	}
	return a, nil
}

func (s *AttemptService) finish(ctx context.Context, a *domain.Attempt, status domain.AttemptStatus) error {
	qs, err := s.questions.ListByExam(ctx, a.ExamID)
	if err != nil {
		return err
	}
	ans, err := s.answers.ListByAttempt(ctx, a.ID)
	if err != nil {
		return err
	}
	graded, score, maxScore := GradeAttempt(qs, ans)
	if err := s.answers.SaveGrades(ctx, graded); err != nil {
		return err
	}
	now := s.clock.Now()
	a.Status = status
	a.FinishedAt = &now
	a.Score = &score
	a.MaxScore = &maxScore
	return s.attempts.Finish(ctx, a)
}

func canView(p domain.Principal, a *domain.Attempt, exam *domain.Exam) bool {
	switch p.Role {
	case domain.RoleStudent:
		return a.StudentID == p.UserID
	case domain.RoleTeacher:
		return exam.AuthorID == p.UserID
	}
	return false
}

func checkSelection(q *domain.Question, optionIDs []int64) ([]int64, error) {
	valid := make(map[int64]bool, len(q.Options))
	for _, o := range q.Options {
		valid[o.ID] = true
	}
	seen := make(map[int64]bool)
	ids := make([]int64, 0, len(optionIDs))
	for _, id := range optionIDs {
		if !valid[id] {
			return nil, &domain.ValidationError{Fields: map[string]string{
				"optionIds": fmt.Sprintf("вариант %d не относится к вопросу %d", id, q.ID),
			}}
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, &domain.ValidationError{Fields: map[string]string{"optionIds": "нужно выбрать хотя бы один вариант"}}
	}
	if q.Kind == domain.KindSingle && len(ids) != 1 {
		return nil, &domain.ValidationError{Fields: map[string]string{"optionIds": "в вопросе с одним ответом выбирается ровно один вариант"}}
	}
	return ids, nil
}
