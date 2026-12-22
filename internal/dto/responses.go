package dto

import (
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/service"
)

type UserResponse struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

func NewUser(u *domain.User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role)}
}

type LoginResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expiresAt"`
	User      UserResponse `json:"user"`
}

type ExamResponse struct {
	ID              int64     `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	DurationMinutes int       `json:"durationMinutes"`
	MaxAttempts     int       `json:"maxAttempts"`
	IsPublished     bool      `json:"isPublished"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func NewExam(e *domain.Exam) ExamResponse {
	return ExamResponse{
		ID: e.ID, Title: e.Title, Description: e.Description, DurationMinutes: e.DurationMinutes,
		MaxAttempts: e.MaxAttempts, IsPublished: e.IsPublished, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}

func NewExams(list []domain.Exam) []ExamResponse {
	out := make([]ExamResponse, 0, len(list))
	for i := range list {
		out = append(out, NewExam(&list[i]))
	}
	return out
}

type OptionResponse struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"isCorrect"`
}

type QuestionResponse struct {
	ID       int64            `json:"id"`
	ExamID   int64            `json:"examId"`
	Text     string           `json:"text"`
	Kind     string           `json:"kind"`
	Points   int              `json:"points"`
	Position int              `json:"position"`
	Options  []OptionResponse `json:"options"`
}

func NewQuestion(q *domain.Question) QuestionResponse {
	r := QuestionResponse{ID: q.ID, ExamID: q.ExamID, Text: q.Text, Kind: string(q.Kind),
		Points: q.Points, Position: q.Position, Options: make([]OptionResponse, 0, len(q.Options))}
	for _, o := range q.Options {
		r.Options = append(r.Options, OptionResponse{ID: o.ID, Text: o.Text, IsCorrect: o.IsCorrect})
	}
	return r
}

func NewQuestions(list []domain.Question) []QuestionResponse {
	out := make([]QuestionResponse, 0, len(list))
	for i := range list {
		out = append(out, NewQuestion(&list[i]))
	}
	return out
}

type AttemptOption struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

type AttemptQuestion struct {
	ID      int64           `json:"id"`
	Text    string          `json:"text"`
	Kind    string          `json:"kind"`
	Points  int             `json:"points"`
	Options []AttemptOption `json:"options"`
	Answer  *AttemptAnswer  `json:"answer"`
}

type AttemptAnswer struct {
	OptionIDs     []int64   `json:"optionIds"`
	SavedAt       time.Time `json:"savedAt"`
	IsCorrect     *bool     `json:"isCorrect,omitempty"`
	PointsAwarded *int      `json:"pointsAwarded,omitempty"`
}

type AttemptResponse struct {
	ID         int64             `json:"id"`
	ExamID     int64             `json:"examId"`
	ExamTitle  string            `json:"examTitle"`
	Status     string            `json:"status"`
	StartedAt  time.Time         `json:"startedAt"`
	DeadlineAt time.Time         `json:"deadlineAt"`
	FinishedAt *time.Time        `json:"finishedAt"`
	Score      *int              `json:"score"`
	MaxScore   *int              `json:"maxScore"`
	Questions  []AttemptQuestion `json:"questions"`
}

func NewAttempt(v *service.AttemptView) AttemptResponse {
	byQuestion := make(map[int64]domain.Answer, len(v.Answers))
	for _, a := range v.Answers {
		byQuestion[a.QuestionID] = a
	}
	r := AttemptResponse{
		ID: v.Attempt.ID, ExamID: v.Exam.ID, ExamTitle: v.Exam.Title, Status: string(v.Attempt.Status),
		StartedAt: v.Attempt.StartedAt, DeadlineAt: v.Attempt.DeadlineAt, FinishedAt: v.Attempt.FinishedAt,
		Score: v.Attempt.Score, MaxScore: v.Attempt.MaxScore,
		Questions: make([]AttemptQuestion, 0, len(v.Questions)),
	}
	for _, q := range v.Questions {
		aq := AttemptQuestion{ID: q.ID, Text: q.Text, Kind: string(q.Kind), Points: q.Points,
			Options: make([]AttemptOption, 0, len(q.Options))}
		for _, o := range q.Options {
			aq.Options = append(aq.Options, AttemptOption{ID: o.ID, Text: o.Text})
		}
		if a, ok := byQuestion[q.ID]; ok {
			aq.Answer = &AttemptAnswer{OptionIDs: a.OptionIDs, SavedAt: a.SavedAt,
				IsCorrect: a.IsCorrect, PointsAwarded: a.PointsAwarded}
		}
		r.Questions = append(r.Questions, aq)
	}
	return r
}

type ResultResponse struct {
	AttemptID    int64      `json:"attemptId"`
	StudentID    int64      `json:"studentId"`
	StudentName  string     `json:"studentName"`
	StudentEmail string     `json:"studentEmail"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"startedAt"`
	FinishedAt   *time.Time `json:"finishedAt"`
	Score        *int       `json:"score"`
	MaxScore     *int       `json:"maxScore"`
}

func NewResults(list []domain.AttemptResult) []ResultResponse {
	out := make([]ResultResponse, 0, len(list))
	for _, r := range list {
		out = append(out, ResultResponse{
			AttemptID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, StudentEmail: r.StudentEmail,
			Status: string(r.Status), StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
			Score: r.Score, MaxScore: r.MaxScore,
		})
	}
	return out
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}
