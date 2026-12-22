package dto

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
	"github.com/kzinvoker14-wq/online-assessment/internal/service"
)

type fieldErrors map[string]string

func (f fieldErrors) add(field, msg string) {
	if _, exists := f[field]; !exists {
		f[field] = msg
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return &domain.ValidationError{Fields: f}
}

func checkLen(f fieldErrors, field, value string, min, max int) {
	n := utf8.RuneCountInString(strings.TrimSpace(value))
	if n < min || n > max {
		f.add(field, fmt.Sprintf("длина от %d до %d символов", min, max))
	}
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

func (r RegisterRequest) Validate() error {
	f := fieldErrors{}
	if _, err := mail.ParseAddress(r.Email); err != nil || strings.Contains(r.Email, " ") {
		f.add("email", "некорректный email")
	}
	if utf8.RuneCountInString(r.Password) < 8 {
		f.add("password", "минимум 8 символов")
	}
	checkLen(f, "fullName", r.FullName, 2, 120)
	if r.Role != string(domain.RoleTeacher) && r.Role != string(domain.RoleStudent) {
		f.add("role", "допустимо teacher или student")
	}
	return f.err()
}

func (r RegisterRequest) ToInput() service.RegisterInput {
	return service.RegisterInput{Email: r.Email, Password: r.Password, FullName: r.FullName, Role: domain.Role(r.Role)}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) Validate() error {
	f := fieldErrors{}
	if strings.TrimSpace(r.Email) == "" {
		f.add("email", "обязательное поле")
	}
	if r.Password == "" {
		f.add("password", "обязательное поле")
	}
	return f.err()
}

type ExamRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"durationMinutes"`
	MaxAttempts     *int   `json:"maxAttempts"`
}

func (r ExamRequest) Validate() error {
	f := fieldErrors{}
	checkLen(f, "title", r.Title, 3, 200)
	if utf8.RuneCountInString(r.Description) > 2000 {
		f.add("description", "не длиннее 2000 символов")
	}
	if r.DurationMinutes < 1 || r.DurationMinutes > 600 {
		f.add("durationMinutes", "от 1 до 600 минут")
	}
	if r.MaxAttempts != nil && (*r.MaxAttempts < 1 || *r.MaxAttempts > 10) {
		f.add("maxAttempts", "от 1 до 10")
	}
	return f.err()
}

func (r ExamRequest) ToInput() service.ExamInput {
	maxAttempts := 1
	if r.MaxAttempts != nil {
		maxAttempts = *r.MaxAttempts
	}
	return service.ExamInput{
		Title:           r.Title,
		Description:     r.Description,
		DurationMinutes: r.DurationMinutes,
		MaxAttempts:     maxAttempts,
	}
}

type OptionRequest struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"isCorrect"`
}

type QuestionRequest struct {
	Text     string          `json:"text"`
	Kind     string          `json:"kind"`
	Points   int             `json:"points"`
	Position *int            `json:"position"`
	Options  []OptionRequest `json:"options"`
}

func (r QuestionRequest) Validate() error {
	f := fieldErrors{}
	checkLen(f, "text", r.Text, 3, 2000)
	if r.Kind != string(domain.KindSingle) && r.Kind != string(domain.KindMultiple) {
		f.add("kind", "допустимо single или multiple")
	}
	if r.Points < 1 || r.Points > 100 {
		f.add("points", "от 1 до 100")
	}
	if r.Position != nil && *r.Position < 1 {
		f.add("position", "должна быть больше 0")
	}
	if len(r.Options) < 2 || len(r.Options) > 10 {
		f.add("options", "от 2 до 10 вариантов")
	}
	correct := 0
	for i, o := range r.Options {
		checkLen(f, fmt.Sprintf("options[%d].text", i), o.Text, 1, 500)
		if o.IsCorrect {
			correct++
		}
	}
	switch {
	case correct == 0:
		f.add("options", "нужен хотя бы один правильный вариант")
	case r.Kind == string(domain.KindSingle) && correct != 1:
		f.add("options", "в вопросе single ровно один правильный вариант")
	}
	return f.err()
}

func (r QuestionRequest) ToInput() service.QuestionInput {
	in := service.QuestionInput{
		Text:     r.Text,
		Kind:     domain.QuestionKind(r.Kind),
		Points:   r.Points,
		Position: r.Position,
	}
	for _, o := range r.Options {
		in.Options = append(in.Options, service.OptionInput{Text: o.Text, IsCorrect: o.IsCorrect})
	}
	return in
}

type AnswerRequest struct {
	OptionIDs []int64 `json:"optionIds"`
}

func (r AnswerRequest) Validate() error {
	f := fieldErrors{}
	if len(r.OptionIDs) == 0 {
		f.add("optionIds", "нужно выбрать хотя бы один вариант")
	}
	return f.err()
}
