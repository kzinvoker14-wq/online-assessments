package domain

import "time"

type Role string

const (
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	FullName     string
	Role         Role
	CreatedAt    time.Time
}

type Exam struct {
	ID              int64
	AuthorID        int64
	Title           string
	Description     string
	DurationMinutes int
	MaxAttempts     int
	IsPublished     bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type QuestionKind string

const (
	KindSingle   QuestionKind = "single"
	KindMultiple QuestionKind = "multiple"
)

type Question struct {
	ID        int64
	ExamID    int64
	Text      string
	Kind      QuestionKind
	Points    int
	Position  int
	Options   []Option
	CreatedAt time.Time
}

type Option struct {
	ID         int64
	QuestionID int64
	Text       string
	IsCorrect  bool
	Position   int
}

type AttemptStatus string

const (
	StatusInProgress AttemptStatus = "in_progress"
	StatusSubmitted  AttemptStatus = "submitted"
	StatusExpired    AttemptStatus = "expired"
)

type Attempt struct {
	ID         int64
	ExamID     int64
	StudentID  int64
	Status     AttemptStatus
	StartedAt  time.Time
	DeadlineAt time.Time
	FinishedAt *time.Time
	Score      *int
	MaxScore   *int
}

type Answer struct {
	AttemptID     int64
	QuestionID    int64
	OptionIDs     []int64
	IsCorrect     *bool
	PointsAwarded *int
	SavedAt       time.Time
}

type AttemptResult struct {
	Attempt
	StudentName  string
	StudentEmail string
}

type Principal struct {
	UserID int64
	Role   Role
}
