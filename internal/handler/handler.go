package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/service"
)

type AuthService interface {
	Register(ctx context.Context, in service.RegisterInput) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*service.LoginResult, error)
	GetUser(ctx context.Context, p domain.Principal, id int64) (*domain.User, error)
}

type ExamService interface {
	Create(ctx context.Context, p domain.Principal, in service.ExamInput) (*domain.Exam, error)
	Get(ctx context.Context, p domain.Principal, id int64) (*domain.Exam, error)
	List(ctx context.Context, p domain.Principal) ([]domain.Exam, error)
	Update(ctx context.Context, p domain.Principal, id int64, in service.ExamInput) (*domain.Exam, error)
	Publish(ctx context.Context, p domain.Principal, id int64) (*domain.Exam, error)
	Delete(ctx context.Context, p domain.Principal, id int64) error
}

type QuestionService interface {
	Create(ctx context.Context, p domain.Principal, examID int64, in service.QuestionInput) (*domain.Question, error)
	ListByExam(ctx context.Context, p domain.Principal, examID int64) ([]domain.Question, error)
	Get(ctx context.Context, p domain.Principal, id int64) (*domain.Question, error)
	Update(ctx context.Context, p domain.Principal, id int64, in service.QuestionInput) (*domain.Question, error)
	Delete(ctx context.Context, p domain.Principal, id int64) error
}

type AttemptService interface {
	Start(ctx context.Context, p domain.Principal, examID int64) (*service.AttemptView, error)
	Get(ctx context.Context, p domain.Principal, id int64) (*service.AttemptView, error)
	SaveAnswer(ctx context.Context, p domain.Principal, attemptID, questionID int64, optionIDs []int64) error
	Submit(ctx context.Context, p domain.Principal, attemptID int64) (*service.AttemptView, error)
	Results(ctx context.Context, p domain.Principal, examID int64) ([]domain.AttemptResult, error)
}

type Handler struct {
	auth      AuthService
	exams     ExamService
	questions QuestionService
	attempts  AttemptService
	tokens    TokenParser
	log       *slog.Logger
}

type Deps struct {
	Auth      AuthService
	Exams     ExamService
	Questions QuestionService
	Attempts  AttemptService
	Tokens    TokenParser
	Log       *slog.Logger
}

func New(d Deps) *Handler {
	return &Handler{auth: d.Auth, exams: d.Exams, questions: d.Questions, attempts: d.Attempts,
		tokens: d.Tokens, log: d.Log}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	teacher := func(f http.HandlerFunc) http.HandlerFunc { return h.only(domain.RoleTeacher, f) }
	student := func(f http.HandlerFunc) http.HandlerFunc { return h.only(domain.RoleStudent, f) }

	mux.HandleFunc("GET /health", h.health)

	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("GET /api/users/{id}", h.authenticated(h.getUser))

	mux.HandleFunc("GET /api/exams", h.authenticated(h.listExams))
	mux.HandleFunc("POST /api/exams", teacher(h.createExam))
	mux.HandleFunc("GET /api/exams/{id}", h.authenticated(h.getExam))
	mux.HandleFunc("PUT /api/exams/{id}", teacher(h.updateExam))
	mux.HandleFunc("DELETE /api/exams/{id}", teacher(h.deleteExam))
	mux.HandleFunc("POST /api/exams/{id}/publish", teacher(h.publishExam))

	mux.HandleFunc("GET /api/exams/{id}/questions", teacher(h.listQuestions))
	mux.HandleFunc("POST /api/exams/{id}/questions", teacher(h.createQuestion))
	mux.HandleFunc("GET /api/questions/{id}", teacher(h.getQuestion))
	mux.HandleFunc("PUT /api/questions/{id}", teacher(h.updateQuestion))
	mux.HandleFunc("DELETE /api/questions/{id}", teacher(h.deleteQuestion))

	mux.HandleFunc("POST /api/exams/{id}/attempts", student(h.startAttempt))
	mux.HandleFunc("GET /api/exams/{id}/results", teacher(h.examResults))
	mux.HandleFunc("GET /api/attempts/{id}", h.authenticated(h.getAttempt))
	mux.HandleFunc("PUT /api/attempts/{id}/answers/{questionId}", student(h.saveAnswer))
	mux.HandleFunc("POST /api/attempts/{id}/submit", student(h.submitAttempt))

	mountDocs(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		h.writeError(w, r, domain.ErrNotFound)
	})

	return h.recoverPanic(logging(h.log, mux))
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
