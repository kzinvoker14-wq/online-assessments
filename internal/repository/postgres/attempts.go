package postgres

import (
	"context"
	"errors"

	"github.com/lib/pq"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type AttemptRepo struct{ db *DB }

func NewAttemptRepo(db *DB) *AttemptRepo { return &AttemptRepo{db: db} }

const attemptColumns = `id, exam_id, student_id, status, started_at, deadline_at, finished_at, score, max_score`

func scanAttempt(row interface{ Scan(...any) error }, a *domain.Attempt) error {
	return row.Scan(&a.ID, &a.ExamID, &a.StudentID, &a.Status, &a.StartedAt, &a.DeadlineAt,
		&a.FinishedAt, &a.Score, &a.MaxScore)
}

func (r *AttemptRepo) Create(ctx context.Context, a *domain.Attempt) error {
	row := r.db.q(ctx).QueryRowContext(ctx,
		`INSERT INTO attempts (exam_id, student_id, status, started_at, deadline_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+attemptColumns,
		a.ExamID, a.StudentID, a.Status, a.StartedAt, a.DeadlineAt)
	return mapErr(scanAttempt(row, a))
}

func (r *AttemptRepo) GetByID(ctx context.Context, id int64) (*domain.Attempt, error) {
	return r.getOne(ctx, `SELECT `+attemptColumns+` FROM attempts WHERE id = $1`, id)
}

func (r *AttemptRepo) GetForUpdate(ctx context.Context, id int64) (*domain.Attempt, error) {
	return r.getOne(ctx, `SELECT `+attemptColumns+` FROM attempts WHERE id = $1 FOR UPDATE`, id)
}

func (r *AttemptRepo) FindOpen(ctx context.Context, examID, studentID int64) (*domain.Attempt, error) {
	a, err := r.getOne(ctx,
		`SELECT `+attemptColumns+` FROM attempts
		 WHERE exam_id = $1 AND student_id = $2 AND status = 'in_progress'
		 FOR UPDATE`, examID, studentID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return a, err
}

func (r *AttemptRepo) getOne(ctx context.Context, query string, args ...any) (*domain.Attempt, error) {
	var a domain.Attempt
	if err := scanAttempt(r.db.q(ctx).QueryRowContext(ctx, query, args...), &a); err != nil {
		return nil, mapErr(err)
	}
	return &a, nil
}

func (r *AttemptRepo) CountByStudent(ctx context.Context, examID, studentID int64) (int, error) {
	var n int
	err := r.db.q(ctx).QueryRowContext(ctx,
		`SELECT count(*) FROM attempts WHERE exam_id = $1 AND student_id = $2`, examID, studentID).Scan(&n)
	return n, err
}

func (r *AttemptRepo) CountByExam(ctx context.Context, examID int64) (int, error) {
	var n int
	err := r.db.q(ctx).QueryRowContext(ctx, `SELECT count(*) FROM attempts WHERE exam_id = $1`, examID).Scan(&n)
	return n, err
}

func (r *AttemptRepo) Finish(ctx context.Context, a *domain.Attempt) error {
	res, err := r.db.q(ctx).ExecContext(ctx,
		`UPDATE attempts SET status = $2, finished_at = $3, score = $4, max_score = $5
		 WHERE id = $1 AND status = 'in_progress'`,
		a.ID, a.Status, a.FinishedAt, a.Score, a.MaxScore)
	if err != nil {
		return err
	}
	if err := expectOne(res); err != nil {
		return domain.Rule("попытка уже завершена")
	}
	return nil
}

func (r *AttemptRepo) ListResults(ctx context.Context, examID int64) ([]domain.AttemptResult, error) {
	rows, err := r.db.q(ctx).QueryContext(ctx,
		`SELECT a.id, a.exam_id, a.student_id, a.status, a.started_at, a.deadline_at,
		        a.finished_at, a.score, a.max_score, u.full_name, u.email
		 FROM attempts a JOIN users u ON u.id = a.student_id
		 WHERE a.exam_id = $1
		 ORDER BY a.started_at`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []domain.AttemptResult{}
	for rows.Next() {
		var r domain.AttemptResult
		if err := rows.Scan(&r.ID, &r.ExamID, &r.StudentID, &r.Status, &r.StartedAt, &r.DeadlineAt,
			&r.FinishedAt, &r.Score, &r.MaxScore, &r.StudentName, &r.StudentEmail); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

type AnswerRepo struct{ db *DB }

func NewAnswerRepo(db *DB) *AnswerRepo { return &AnswerRepo{db: db} }

func (r *AnswerRepo) Upsert(ctx context.Context, a *domain.Answer) error {
	err := r.db.q(ctx).QueryRowContext(ctx,
		`INSERT INTO answers (attempt_id, question_id, option_ids)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (attempt_id, question_id)
		 DO UPDATE SET option_ids = EXCLUDED.option_ids, saved_at = now()
		 RETURNING saved_at`,
		a.AttemptID, a.QuestionID, pq.Array(a.OptionIDs)).Scan(&a.SavedAt)
	return mapErr(err)
}

func (r *AnswerRepo) ListByAttempt(ctx context.Context, attemptID int64) ([]domain.Answer, error) {
	rows, err := r.db.q(ctx).QueryContext(ctx,
		`SELECT attempt_id, question_id, option_ids, is_correct, points_awarded, saved_at
		 FROM answers WHERE attempt_id = $1 ORDER BY question_id`, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	answers := []domain.Answer{}
	for rows.Next() {
		var a domain.Answer
		if err := rows.Scan(&a.AttemptID, &a.QuestionID, pq.Array(&a.OptionIDs), &a.IsCorrect,
			&a.PointsAwarded, &a.SavedAt); err != nil {
			return nil, err
		}
		answers = append(answers, a)
	}
	return answers, rows.Err()
}

func (r *AnswerRepo) SaveGrades(ctx context.Context, answers []domain.Answer) error {
	for _, a := range answers {
		if _, err := r.db.q(ctx).ExecContext(ctx,
			`UPDATE answers SET is_correct = $3, points_awarded = $4
			 WHERE attempt_id = $1 AND question_id = $2`,
			a.AttemptID, a.QuestionID, a.IsCorrect, a.PointsAwarded); err != nil {
			return err
		}
	}
	return nil
}
