package service

import (
	"context"
	"strings"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/repository"
)

type QuestionService struct {
	exams     *ExamService
	questions repository.QuestionRepository
}

func NewQuestionService(exams *ExamService, questions repository.QuestionRepository) *QuestionService {
	return &QuestionService{exams: exams, questions: questions}
}

type OptionInput struct {
	Text      string
	IsCorrect bool
}

type QuestionInput struct {
	Text     string
	Kind     domain.QuestionKind
	Points   int
	Position *int
	Options  []OptionInput
}

func (s *QuestionService) editableExam(ctx context.Context, p domain.Principal, examID int64) (*domain.Exam, error) {
	e, err := s.exams.ownExam(ctx, p, examID)
	if err != nil {
		return nil, err
	}
	if e.IsPublished {
		return nil, domain.Rule("вопросы опубликованного экзамена менять нельзя")
	}
	return e, nil
}

func (s *QuestionService) Create(ctx context.Context, p domain.Principal, examID int64, in QuestionInput) (*domain.Question, error) {
	if _, err := s.editableExam(ctx, p, examID); err != nil {
		return nil, err
	}
	q := buildQuestion(in)
	q.ExamID = examID
	if in.Position == nil {
		n, err := s.questions.CountByExam(ctx, examID)
		if err != nil {
			return nil, err
		}
		q.Position = n + 1
	}
	if err := s.questions.Create(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *QuestionService) ListByExam(ctx context.Context, p domain.Principal, examID int64) ([]domain.Question, error) {
	if _, err := s.exams.ownExam(ctx, p, examID); err != nil {
		return nil, err
	}
	return s.questions.ListByExam(ctx, examID)
}

func (s *QuestionService) Get(ctx context.Context, p domain.Principal, id int64) (*domain.Question, error) {
	q, err := s.questions.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.exams.ownExam(ctx, p, q.ExamID); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *QuestionService) Update(ctx context.Context, p domain.Principal, id int64, in QuestionInput) (*domain.Question, error) {
	old, err := s.questions.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.editableExam(ctx, p, old.ExamID); err != nil {
		return nil, err
	}
	q := buildQuestion(in)
	q.ID = old.ID
	q.ExamID = old.ExamID
	q.CreatedAt = old.CreatedAt
	if in.Position == nil {
		q.Position = old.Position
	}
	if err := s.questions.Update(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *QuestionService) Delete(ctx context.Context, p domain.Principal, id int64) error {
	q, err := s.questions.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.editableExam(ctx, p, q.ExamID); err != nil {
		return err
	}
	return s.questions.Delete(ctx, id)
}

func buildQuestion(in QuestionInput) *domain.Question {
	q := &domain.Question{
		Text:    strings.TrimSpace(in.Text),
		Kind:    in.Kind,
		Points:  in.Points,
		Options: make([]domain.Option, 0, len(in.Options)),
	}
	if in.Position != nil {
		q.Position = *in.Position
	}
	for _, o := range in.Options {
		q.Options = append(q.Options, domain.Option{Text: strings.TrimSpace(o.Text), IsCorrect: o.IsCorrect})
	}
	return q
}
