package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/migrate"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
	"github.com/Alexander272/generate_signature/backend/internal/server"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/internal/transport"
	postgresdb "github.com/Alexander272/generate_signature/backend/pkg/database/postgres"
	"github.com/Alexander272/generate_signature/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		logger.Error("startup failed", logger.ErrAttr(err))
		os.Exit(1)
	}
}

func run() error {
	// Dev-секреты лежат в .env рядом с рабочей папкой; реальные env
	// имеют приоритет. В контейнере файла нет — и не нужно, всё снаружи.
	dotenvPath := os.Getenv("DOTENV_PATH")
	if dotenvPath == "" {
		dotenvPath = ".env"
	}
	if err := config.LoadDotEnv(dotenvPath); err != nil {
		return fmt.Errorf("load dotenv %s: %w", dotenvPath, err)
	}

	// В контейнере конфиг лежит в /configs (рабочая папка образа — корень),
	// локально — backend/configs; относительный путь работает в обоих.
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}

	conf, err := config.Init(cfgPath)
	if err != nil {
		return fmt.Errorf("read config %s: %w", cfgPath, err)
	}
	setupLogger(conf)

	ctx := context.Background()
	pool, err := postgresdb.NewPostgresDB(ctx, &postgresdb.Config{
		Host:     conf.Postgres.Host,
		Port:     conf.Postgres.Port,
		Username: conf.Postgres.Username,
		Password: conf.Postgres.Password,
		DBName:   conf.Postgres.DbName,
		SSLMode:  conf.Postgres.SSLMode,
	})
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	if err := migrate.Migrate(pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	repo := repository.NewRepository(pool, conf.Auth)
	svc := services.NewServices(&services.Deps{Ctx: ctx, Conf: conf, Repo: repo})

	handler := transport.NewHandler(svc)
	srv := server.NewServer(conf, handler.Init(conf))

	logger.Info("starting server", logger.StringAttr("port", conf.Http.Port))

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run() }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("server: %w", err)
	case sig := <-sigCh:
		logger.Info("shutdown signal received", logger.StringAttr("signal", sig.String()))
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Stop(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

func setupLogger(conf *config.Config) {
	var level slog.Level
	switch strings.ToLower(conf.LogLevel) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	logger.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: conf.LogSource,
	})))
}
