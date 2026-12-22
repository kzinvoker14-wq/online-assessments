package service

import (
	"context"
	"sort"
	"time"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type memStore struct {
	nextID    int64
	users     map[int64]*domain.User
	exams     map[int64]*domain.Exam
	questions map[int64]*domain.Question
	attempts  map[int64]*domain.Attempt
	answers   map[[2]int64]*domain.Answer
}

func newMemStore() *memStore {
	return &memStore{
		users:     map[int64]*domain.User{},
		exams:     map[int64]*domain.Exam{},
		questions: map[int64]*domain.Question{},
		attempts:  map[int64]*domain.Attempt{},
		answers:   map[[2]int64]*domain.Answer{},
	}
}

func (m *memStore) id() int64 { m.nextID++; return m.nextID }

func (m *memStore) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type userRepo struct{ *memStore }

func (r userRepo) Create(_ context.Context, u *domain.User) error {
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return domain.ErrConflict
		}
	}
	u.ID = r.id()
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

func (r userRepo) GetByID(_ context.Context, id int64) (*domain.User, error) {
	if u, ok := r.users[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (r userRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

type examRepo struct{ *memStore }

func (r examRepo) Create(_ context.Context, e *domain.Exam) error {
	e.ID = r.id()
	cp := *e
	r.exams[e.ID] = &cp
	return nil
}

func (r examRepo) GetByID(_ context.Context, id int64) (*domain.Exam, error) {
	if e, ok := r.exams[id]; ok {
		cp := *e
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (r examRepo) ListByAuthor(_ context.Context, authorID int64) ([]domain.Exam, error) {
	out := []domain.Exam{}
	for _, e := range r.exams {
		if e.AuthorID == authorID {
			out = append(out, *e)
		}
	}
	return out, nil
}

func (r examRepo) ListPublished(_ context.Context) ([]domain.Exam, error) {
	out := []domain.Exam{}
	for _, e := range r.exams {
		if e.IsPublished {
			out = append(out, *e)
		}
	}
	return out, nil
}

func (r examRepo) Update(_ context.Context, e *domain.Exam) error {
	if _, ok := r.exams[e.ID]; !ok {
		return domain.ErrNotFound
	}
	cp := *e
	r.exams[e.ID] = &cp
	return nil
}

func (r examRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.exams[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.exams, id)
	return nil
}

type questionRepo struct{ *memStore }

func (r questionRepo) Create(_ context.Context, q *domain.Question) error {
	q.ID = r.id()
	for i := range q.Options {
		q.Options[i].ID = r.id()
		q.Options[i].QuestionID = q.ID
	}
	cp := *q
	cp.Options = append([]domain.Option(nil), q.Options...)
	r.questions[q.ID] = &cp
	return nil
}

func (r questionRepo) GetByID(_ context.Context, id int64) (*domain.Question, error) {
	if q, ok := r.questions[id]; ok {
		cp := *q
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (r questionRepo) ListByExam(_ context.Context, examID int64) ([]domain.Question, error) {
	out := []domain.Question{}
	for _, q := range r.questions {
		if q.ExamID == examID {
			out = append(out, *q)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r questionRepo) CountByExam(ctx context.Context, examID int64) (int, error) {
	qs, _ := r.ListByExam(ctx, examID)
	return len(qs), nil
}

func (r questionRepo) Update(_ context.Context, q *domain.Question) error {
	if _, ok := r.questions[q.ID]; !ok {
		return domain.ErrNotFound
	}
	for i := range q.Options {
		q.Options[i].ID = r.id()
	}
	cp := *q
	r.questions[q.ID] = &cp
	return nil
}

func (r questionRepo) Delete(_ context.Context, id int64) error {
	delete(r.questions, id)
	return nil
}

type attemptRepo struct{ *memStore }

func (r attemptRepo) Create(_ context.Context, a *domain.Attempt) error {
	for _, x := range r.attempts {
		if x.ExamID == a.ExamID && x.StudentID == a.StudentID && x.Status == domain.StatusInProgress {
			return domain.ErrConflict
		}
	}
	a.ID = r.id()
	cp := *a
	r.attempts[a.ID] = &cp
	return nil
}

func (r attemptRepo) GetByID(_ context.Context, id int64) (*domain.Attempt, error) {
	if a, ok := r.attempts[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (r attemptRepo) GetForUpdate(ctx context.Context, id int64) (*domain.Attempt, error) {
	return r.GetByID(ctx, id)
}

func (r attemptRepo) FindOpen(_ context.Context, examID, studentID int64) (*domain.Attempt, error) {
	for _, a := range r.attempts {
		if a.ExamID == examID && a.StudentID == studentID && a.Status == domain.StatusInProgress {
			cp := *a
			return &cp, nil
		}
	}
	return nil, nil
}

func (r attemptRepo) CountByStudent(_ context.Context, examID, studentID int64) (int, error) {
	n := 0
	for _, a := range r.attempts {
		if a.ExamID == examID && a.StudentID == studentID {
			n++
		}
	}
	return n, nil
}

func (r attemptRepo) CountByExam(_ context.Context, examID int64) (int, error) {
	n := 0
	for _, a := range r.attempts {
		if a.ExamID == examID {
			n++
		}
	}
	return n, nil
}

func (r attemptRepo) Finish(_ context.Context, a *domain.Attempt) error {
	cur, ok := r.attempts[a.ID]
	if !ok || cur.Status != domain.StatusInProgress {
		return domain.Rule("попытка уже завершена")
	}
	cp := *a
	r.attempts[a.ID] = &cp
	return nil
}

func (r attemptRepo) ListResults(_ context.Context, examID int64) ([]domain.AttemptResult, error) {
	out := []domain.AttemptResult{}
	for _, a := range r.attempts {
		if a.ExamID == examID {
			out = append(out, domain.AttemptResult{Attempt: *a})
		}
	}
	return out, nil
}

type answerRepo struct{ *memStore }

func (r answerRepo) Upsert(_ context.Context, a *domain.Answer) error {
	a.SavedAt = time.Now()
	cp := *a
	r.answers[[2]int64{a.AttemptID, a.QuestionID}] = &cp
	return nil
}

func (r answerRepo) ListByAttempt(_ context.Context, attemptID int64) ([]domain.Answer, error) {
	out := []domain.Answer{}
	for k, a := range r.answers {
		if k[0] == attemptID {
			out = append(out, *a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].QuestionID < out[j].QuestionID })
	return out, nil
}

func (r answerRepo) SaveGrades(_ context.Context, answers []domain.Answer) error {
	for _, a := range answers {
		cp := a
		r.answers[[2]int64{a.AttemptID, a.QuestionID}] = &cp
	}
	return nil
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }
func newClock() *fakeClock                   { return &fakeClock{now: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)} }

type env struct {
	store     *memStore
	clock     *fakeClock
	exams     *ExamService
	questions *QuestionService
	attempts  *AttemptService
}

func newEnv() *env {
	s := newMemStore()
	clock := newClock()
	exams := NewExamService(examRepo{s}, questionRepo{s}, attemptRepo{s})
	return &env{
		store:     s,
		clock:     clock,
		exams:     exams,
		questions: NewQuestionService(exams, questionRepo{s}),
		attempts:  NewAttemptService(s, examRepo{s}, questionRepo{s}, attemptRepo{s}, answerRepo{s}, clock),
	}
}

var (
	teacher      = domain.Principal{UserID: 100, Role: domain.RoleTeacher}
	otherTeacher = domain.Principal{UserID: 101, Role: domain.RoleTeacher}
	student      = domain.Principal{UserID: 200, Role: domain.RoleStudent}
)

func (e *env) publishedExam(maxAttempts int) (*domain.Exam, []*domain.Question) {
	ctx := context.Background()
	exam, err := e.exams.Create(ctx, teacher, ExamInput{Title: "SQL", DurationMinutes: 30, MaxAttempts: maxAttempts})
	if err != nil {
		panic(err)
	}
	q1, err := e.questions.Create(ctx, teacher, exam.ID, QuestionInput{
		Text: "DELETE или DROP?", Kind: domain.KindSingle, Points: 2,
		Options: []OptionInput{{Text: "DELETE", IsCorrect: true}, {Text: "DROP"}},
	})
	if err != nil {
		panic(err)
	}
	q2, err := e.questions.Create(ctx, teacher, exam.ID, QuestionInput{
		Text: "Агрегатные функции", Kind: domain.KindMultiple, Points: 3,
		Options: []OptionInput{{Text: "SUM", IsCorrect: true}, {Text: "COUNT", IsCorrect: true}, {Text: "LIKE"}},
	})
	if err != nil {
		panic(err)
	}
	if _, err := e.exams.Publish(ctx, teacher, exam.ID); err != nil {
		panic(err)
	}
	return exam, []*domain.Question{q1, q2}
}
