package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/infrastructure/config"
	httpserver "pagemates/backend/internal/infrastructure/http"
	"pagemates/backend/internal/infrastructure/http/handlers"
	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/infrastructure/security"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := persistence.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("PostgreSQL connection established")
	users := persistence.NewUserRepository(db)
	passwords := security.Argon2Hasher{}
	tokens, err := security.NewTokens(cfg.AuthSecret, cfg.AuthTokenTTL)
	if err != nil {
		return err
	}
	access := application.NewGetThread(users, persistence.NewThreadRepository(db))
	api := handlers.NewAPI(
		application.NewRegisterUser(users, passwords),
		application.NewLoginUser(users, passwords, tokens),
		application.NewProfile(users),
		application.NewCreateThread(users, persistence.NewThreadRepository(db)),
		access,
		application.NewComments(access, users, persistence.NewCommentRepository(db), security.NewCommentCursors(cfg.AuthSecret)),
		application.NewSearchThreads(users, persistence.NewThreadRepository(db), security.NewSearchCursors(cfg.AuthSecret)),
	)
	server := httpserver.NewServer(cfg.HTTPAddr, httpserver.NewHandler(api, tokens, logger))
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return err
	}
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.Serve(listener) }()
	logger.Info("HTTP server started", "address", listener.Addr().String())
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		logger.Info("shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
