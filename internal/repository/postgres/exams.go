package postgres

import (
	"context"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type ExamRepo struct{ db *DB }

func NewExamRepo(db *DB) *ExamRepo { return &ExamRepo{db: db} }

const examColumns = `id, author_id, title, description, duration_minutes, max_attempts, is_published, created_at, updated_at`

func scanExam(row interface{ Scan(...any) error }, e *domain.Exam) error {
	return row.Scan(&e.ID, &e.AuthorID, &e.Title, &e.Description, &e.DurationMinutes,
		&e.MaxAttempts, &e.IsPublished, &e.CreatedAt, &e.UpdatedAt)
}

func (r *ExamRepo) Create(ctx context.Context, e *domain.Exam) error {
	row := r.db.q(ctx).QueryRowContext(ctx,
		`INSERT INTO exams (author_id, title, description, duration_minutes, max_attempts)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+examColumns,
		e.AuthorID, e.Title, e.Description, e.DurationMinutes, e.MaxAttempts,
	)
	return mapErr(scanExam(row, e))
}

func (r *ExamRepo) GetByID(ctx context.Context, id int64) (*domain.Exam, error) {
	var e domain.Exam
	row := r.db.q(ctx).QueryRowContext(ctx, `SELECT `+examColumns+` FROM exams WHERE id = $1`, id)
	if err := scanExam(row, &e); err != nil {
		return nil, mapErr(err)
	}
	return &e, nil
}

func (r *ExamRepo) ListByAuthor(ctx context.Context, authorID int64) ([]domain.Exam, error) {
	return r.list(ctx, `SELECT `+examColumns+` FROM exams WHERE author_id = $1 ORDER BY id`, authorID)
}

func (r *ExamRepo) ListPublished(ctx context.Context) ([]domain.Exam, error) {
	return r.list(ctx, `SELECT `+examColumns+` FROM exams WHERE is_published ORDER BY id`)
}

func (r *ExamRepo) list(ctx context.Context, query string, args ...any) ([]domain.Exam, error) {
	rows, err := r.db.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exams := []domain.Exam{}
	for rows.Next() {
		var e domain.Exam
		if err := scanExam(rows, &e); err != nil {
			return nil, err
		}
		exams = append(exams, e)
	}
	return exams, rows.Err()
}

func (r *ExamRepo) Update(ctx context.Context, e *domain.Exam) error {
	row := r.db.q(ctx).QueryRowContext(ctx,
		`UPDATE exams
		 SET title = $2, description = $3, duration_minutes = $4, max_attempts = $5,
		     is_published = $6, updated_at = now()
		 WHERE id = $1
		 RETURNING `+examColumns,
		e.ID, e.Title, e.Description, e.DurationMinutes, e.MaxAttempts, e.IsPublished,
	)
	return mapErr(scanExam(row, e))
}

func (r *ExamRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.q(ctx).ExecContext(ctx, `DELETE FROM exams WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	return expectOne(res)
}
