CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    full_name     TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('teacher', 'student')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE exams (
    id               BIGSERIAL PRIMARY KEY,
    author_id        BIGINT      NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    title            TEXT        NOT NULL,
    description      TEXT        NOT NULL DEFAULT '',
    duration_minutes INT         NOT NULL CHECK (duration_minutes BETWEEN 1 AND 600),
    max_attempts     INT         NOT NULL DEFAULT 1 CHECK (max_attempts BETWEEN 1 AND 10),
    is_published     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_exams_author ON exams (author_id);

CREATE TABLE questions (
    id         BIGSERIAL PRIMARY KEY,
    exam_id    BIGINT      NOT NULL REFERENCES exams (id) ON DELETE CASCADE,
    text       TEXT        NOT NULL,
    kind       TEXT        NOT NULL CHECK (kind IN ('single', 'multiple')),
    points     INT         NOT NULL CHECK (points BETWEEN 1 AND 100),
    position   INT         NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_questions_exam ON questions (exam_id, position);

CREATE TABLE options (
    id          BIGSERIAL PRIMARY KEY,
    question_id BIGINT  NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    text        TEXT    NOT NULL,
    is_correct  BOOLEAN NOT NULL,
    position    INT     NOT NULL DEFAULT 0
);
CREATE INDEX idx_options_question ON options (question_id, position);

CREATE TABLE attempts (
    id           BIGSERIAL PRIMARY KEY,
    exam_id      BIGINT      NOT NULL REFERENCES exams (id) ON DELETE RESTRICT,
    student_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    status       TEXT        NOT NULL CHECK (status IN ('in_progress', 'submitted', 'expired')),
    started_at   TIMESTAMPTZ NOT NULL,
    deadline_at  TIMESTAMPTZ NOT NULL,
    finished_at  TIMESTAMPTZ,
    score        INT,
    max_score    INT
);
CREATE INDEX idx_attempts_exam ON attempts (exam_id);
CREATE UNIQUE INDEX uq_attempts_open ON attempts (exam_id, student_id) WHERE status = 'in_progress';

CREATE TABLE answers (
    attempt_id     BIGINT      NOT NULL REFERENCES attempts (id) ON DELETE CASCADE,
    question_id    BIGINT      NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    option_ids     BIGINT[]    NOT NULL,
    is_correct     BOOLEAN,
    points_awarded INT,
    saved_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (attempt_id, question_id)
);
