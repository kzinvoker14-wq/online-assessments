package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/dto"
	"github.com/kzinvoker14-wq/online-assessment/internal/service"
)

type stubExams struct{ ExamService }

func (stubExams) Create(_ context.Context, _ domain.Principal, in service.ExamInput) (*domain.Exam, error) {
	return &domain.Exam{ID: 7, Title: in.Title, DurationMinutes: in.DurationMinutes, MaxAttempts: in.MaxAttempts}, nil
}

func (stubExams) Get(_ context.Context, _ domain.Principal, id int64) (*domain.Exam, error) {
	if id == 7 {
		return &domain.Exam{ID: 7}, nil
	}
	return nil, domain.ErrNotFound
}

func (stubExams) Delete(context.Context, domain.Principal, int64) error {
	return errors.New("db is down")
}

type stubTokens map[string]domain.Principal

func (s stubTokens) Parse(token string) (domain.Principal, error) {
	if p, ok := s[token]; ok {
		return p, nil
	}
	return domain.Principal{}, domain.ErrUnauthorized
}

func newTestServer() http.Handler {
	h := New(Deps{
		Exams: stubExams{},
		Tokens: stubTokens{
			"teacher": {UserID: 1, Role: domain.RoleTeacher},
			"student": {UserID: 2, Role: domain.RoleStudent},
		},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return h.Routes()
}

func do(t *testing.T, srv http.Handler, method, path, token, body string) (*httptest.ResponseRecorder, dto.ErrorResponse) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var e dto.ErrorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &e)
	return rec, e
}

func TestStatusCodes(t *testing.T) {
	srv := newTestServer()
	tests := []struct {
		name, method, path, token, body string
		wantStatus                      int
		wantCode                        string
	}{
		{"без токена", "GET", "/api/exams/7", "", "", 401, "unauthorized"},
		{"битый токен", "GET", "/api/exams/7", "garbage", "", 401, "unauthorized"},
		{"студент создаёт экзамен", "POST", "/api/exams", "student", `{}`, 403, "forbidden"},
		{"id не число", "GET", "/api/exams/abc", "teacher", "", 400, "bad_request"},
		{"нет экзамена", "GET", "/api/exams/999", "teacher", "", 404, "not_found"},
		{"битый JSON", "POST", "/api/exams", "teacher", `{"title":`, 400, "bad_request"},
		{"неизвестное поле", "POST", "/api/exams", "teacher", `{"title":"Экзамен","durationMinutes":10,"hack":1}`, 400, "bad_request"},
		{"неверный тип", "POST", "/api/exams", "teacher", `{"title":"Экзамен","durationMinutes":"10"}`, 400, "bad_request"},
		{"валидация", "POST", "/api/exams", "teacher", `{"title":"Э","durationMinutes":0}`, 400, "validation_failed"},
		{"неизвестный маршрут", "GET", "/api/nothing", "", "", 404, "not_found"},
		{"внутренняя ошибка", "DELETE", "/api/exams/7", "teacher", "", 500, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec, e := do(t, srv, tt.method, tt.path, tt.token, tt.body)
			if rec.Code != tt.wantStatus || e.Error.Code != tt.wantCode {
				t.Fatalf("got %d %q, want %d %q; body=%s", rec.Code, e.Error.Code, tt.wantStatus, tt.wantCode, rec.Body)
			}
		})
	}
}

func TestCreateReturnsLocation(t *testing.T) {
	rec, _ := do(t, newTestServer(), "POST", "/api/exams", "teacher", `{"title":"Экзамен по SQL","durationMinutes":30}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != "/api/exams/7" {
		t.Fatalf("Location = %q", loc)
	}
}

func TestValidationErrorListsFields(t *testing.T) {
	_, e := do(t, newTestServer(), "POST", "/api/exams", "teacher", `{"title":"Э","durationMinutes":0}`)
	if e.Error.Fields["title"] == "" || e.Error.Fields["durationMinutes"] == "" {
		t.Fatalf("в ответе должны быть поля с ошибками: %+v", e.Error.Fields)
	}
}
