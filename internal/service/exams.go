package service

import (
	"context"
	"errors"
	"strings"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/repository"
)

type ExamService struct {
	exams     repository.ExamRepository
	questions repository.QuestionRepository
	attempts  repository.AttemptRepository
}

func NewExamService(exams repository.ExamRepository, questions repository.QuestionRepository,
	attempts repository.AttemptRepository) *ExamService {
	return &ExamService{exams: exams, questions: questions, attempts: attempts}
}

type ExamInput struct {
	Title           string
	Description     string
	DurationMinutes int
	MaxAttempts     int
}

func (s *ExamService) Create(ctx context.Context, p domain.Principal, in ExamInput) (*domain.Exam, error) {
	if err := requireTeacher(p); err != nil {
		return nil, err
	}
	e := &domain.Exam{
		AuthorID:        p.UserID,
		Title:           strings.TrimSpace(in.Title),
		Description:     strings.TrimSpace(in.Description),
		DurationMinutes: in.DurationMinutes,
		MaxAttempts:     in.MaxAttempts,
	}
	if err := s.exams.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *ExamService) Get(ctx context.Context, p domain.Principal, id int64) (*domain.Exam, error) {
	e, err := s.exams.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	switch p.Role {
	case domain.RoleTeacher:
		if e.AuthorID != p.UserID {
			return nil, domain.ErrNotFound
		}
	case domain.RoleStudent:
		if !e.IsPublished {
			return nil, domain.ErrNotFound
		}
	}
	return e, nil
}

func (s *ExamService) List(ctx context.Context, p domain.Principal) ([]domain.Exam, error) {
	if p.Role == domain.RoleTeacher {
		return s.exams.ListByAuthor(ctx, p.UserID)
	}
	return s.exams.ListPublished(ctx)
}

func (s *ExamService) ownExam(ctx context.Context, p domain.Principal, id int64) (*domain.Exam, error) {
	if err := requireTeacher(p); err != nil {
		return nil, err
	}
	return s.Get(ctx, p, id)
}

func (s *ExamService) Update(ctx context.Context, p domain.Principal, id int64, in ExamInput) (*domain.Exam, error) {
	e, err := s.ownExam(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if e.IsPublished {
		return nil, domain.Rule("опубликованный экзамен нельзя изменять")
	}
	e.Title = strings.TrimSpace(in.Title)
	e.Description = strings.TrimSpace(in.Description)
	e.DurationMinutes = in.DurationMinutes
	e.MaxAttempts = in.MaxAttempts
	if err := s.exams.Update(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *ExamService) Publish(ctx context.Context, p domain.Principal, id int64) (*domain.Exam, error) {
	e, err := s.ownExam(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if e.IsPublished {
		return e, nil
	}
	n, err := s.questions.CountByExam(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, domain.Rule("нельзя опубликовать экзамен без вопросов")
	}
	e.IsPublished = true
	if err := s.exams.Update(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *ExamService) Delete(ctx context.Context, p domain.Principal, id int64) error {
	if _, err := s.ownExam(ctx, p, id); err != nil {
		return err
	}
	n, err := s.attempts.CountByExam(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.Rule("по экзамену уже есть попытки, удаление уничтожит результаты")
	}
	err = s.exams.Delete(ctx, id)
	if errors.Is(err, domain.ErrConflict) {

		return domain.Rule("по экзамену уже есть попытки, удаление уничтожит результаты")
	}
	return err
}
