package postgres

import (
	"context"

	"github.com/lib/pq"

	"github.com/kzinvoker14-wq/online-assessment/internal/domain"
)

type QuestionRepo struct{ db *DB }

func NewQuestionRepo(db *DB) *QuestionRepo { return &QuestionRepo{db: db} }

func (r *QuestionRepo) Create(ctx context.Context, q *domain.Question) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		err := r.db.q(ctx).QueryRowContext(ctx,
			`INSERT INTO questions (exam_id, text, kind, points, position)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id, created_at`,
			q.ExamID, q.Text, q.Kind, q.Points, q.Position,
		).Scan(&q.ID, &q.CreatedAt)
		if err != nil {
			return mapErr(err)
		}
		return r.insertOptions(ctx, q)
	})
}

func (r *QuestionRepo) insertOptions(ctx context.Context, q *domain.Question) error {
	for i := range q.Options {
		o := &q.Options[i]
		o.QuestionID = q.ID
		o.Position = i + 1
		err := r.db.q(ctx).QueryRowContext(ctx,
			`INSERT INTO options (question_id, text, is_correct, position)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			o.QuestionID, o.Text, o.IsCorrect, o.Position,
		).Scan(&o.ID)
		if err != nil {
			return mapErr(err)
		}
	}
	return nil
}

func (r *QuestionRepo) GetByID(ctx context.Context, id int64) (*domain.Question, error) {
	qs, err := r.load(ctx, `WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if len(qs) == 0 {
		return nil, domain.ErrNotFound
	}
	return &qs[0], nil
}

func (r *QuestionRepo) ListByExam(ctx context.Context, examID int64) ([]domain.Question, error) {
	return r.load(ctx, `WHERE exam_id = $1`, examID)
}

func (r *QuestionRepo) load(ctx context.Context, where string, arg any) ([]domain.Question, error) {
	rows, err := r.db.q(ctx).QueryContext(ctx,
		`SELECT id, exam_id, text, kind, points, position, created_at
		 FROM questions `+where+` ORDER BY position, id`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := []domain.Question{}
	index := map[int64]int{}
	ids := []int64{}
	for rows.Next() {
		var q domain.Question
		if err := rows.Scan(&q.ID, &q.ExamID, &q.Text, &q.Kind, &q.Points, &q.Position, &q.CreatedAt); err != nil {
			return nil, err
		}
		q.Options = []domain.Option{}
		index[q.ID] = len(questions)
		ids = append(ids, q.ID)
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return questions, nil
	}

	optRows, err := r.db.q(ctx).QueryContext(ctx,
		`SELECT id, question_id, text, is_correct, position
		 FROM options WHERE question_id = ANY($1) ORDER BY question_id, position`,
		pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer optRows.Close()

	for optRows.Next() {
		var o domain.Option
		if err := optRows.Scan(&o.ID, &o.QuestionID, &o.Text, &o.IsCorrect, &o.Position); err != nil {
			return nil, err
		}
		i := index[o.QuestionID]
		questions[i].Options = append(questions[i].Options, o)
	}
	return questions, optRows.Err()
}

func (r *QuestionRepo) CountByExam(ctx context.Context, examID int64) (int, error) {
	var n int
	err := r.db.q(ctx).QueryRowContext(ctx, `SELECT count(*) FROM questions WHERE exam_id = $1`, examID).Scan(&n)
	return n, err
}

func (r *QuestionRepo) Update(ctx context.Context, q *domain.Question) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		res, err := r.db.q(ctx).ExecContext(ctx,
			`UPDATE questions SET text = $2, kind = $3, points = $4, position = $5 WHERE id = $1`,
			q.ID, q.Text, q.Kind, q.Points, q.Position)
		if err != nil {
			return mapErr(err)
		}
		if err := expectOne(res); err != nil {
			return err
		}
		if _, err := r.db.q(ctx).ExecContext(ctx, `DELETE FROM options WHERE question_id = $1`, q.ID); err != nil {
			return err
		}
		return r.insertOptions(ctx, q)
	})
}

func (r *QuestionRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.q(ctx).ExecContext(ctx, `DELETE FROM questions WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	return expectOne(res)
}
