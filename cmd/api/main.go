package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/kzinvoker14-wq/online-assessment/internal/auth"
	"github.com/kzinvoker14-wq/online-assessment/internal/config"
	"github.com/kzinvoker14-wq/online-assessment/internal/handler"
	"github.com/kzinvoker14-wq/online-assessment/internal/migrate"
	"github.com/kzinvoker14-wq/online-assessment/internal/repository/postgres"
	"github.com/kzinvoker14-wq/online-assessment/internal/service"
	"github.com/kzinvoker14-wq/online-assessment/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	pool.SetMaxOpenConns(20)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.PingContext(pingCtx); err != nil {
		return err
	}
	if err := migrate.Up(ctx, pool, migrations.FS, log); err != nil {
		return err
	}

	db := postgres.NewDB(pool)
	users := postgres.NewUserRepo(db)
	exams := postgres.NewExamRepo(db)
	questions := postgres.NewQuestionRepo(db)
	attempts := postgres.NewAttemptRepo(db)
	answers := postgres.NewAnswerRepo(db)

	jwt := auth.NewJWT(cfg.JWTSecret, cfg.JWTTTL)
	examSvc := service.NewExamService(exams, questions, attempts)

	h := handler.New(handler.Deps{
		Auth:      service.NewAuthService(users, auth.PBKDF2Hasher{Iterations: auth.DefaultIterations}, jwt),
		Exams:     examSvc,
		Questions: service.NewQuestionService(examSvc, questions),
		Attempts:  service.NewAttemptService(db, exams, questions, attempts, answers, service.SystemClock{}),
		Tokens:    jwt,
		Log:       log,
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
