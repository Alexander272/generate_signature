package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
	"github.com/Alexander272/generate_signature/backend/internal/server"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/internal/transport"
	"github.com/Alexander272/generate_signature/backend/pkg/logger"
	"github.com/Alexander272/generate_signature/backend/pkg/postgres"
	"github.com/subosito/gotenv"
)

func main() {
	//* Init config
	if err := gotenv.Load(".env"); err != nil {
		log.Printf("warning: error loading .env file: %s", err.Error())
	}

	conf, err := config.Init("configs/config.yaml")
	if err != nil {
		log.Fatalf("error initializing configs: %s", err.Error())
	}
	logger.NewLogger(logger.WithLevel(conf.LogLevel), logger.WithAddSource(conf.LogSource))

	//* Dependencies
	db, err := postgres.NewPostgresDB(postgres.Config{
		Host:     conf.Postgres.Host,
		Port:     conf.Postgres.Port,
		Username: conf.Postgres.Username,
		Password: conf.Postgres.Password,
		DBName:   conf.Postgres.DbName,
		SSLMode:  conf.Postgres.SSLMode,
	})
	if err != nil {
		log.Fatalf("failed to initialize db: %s", err.Error())
	}

	if err := postgres.Migrate(db, "migrations"); err != nil {
		log.Fatalf("failed to migrate: %s", err.Error())
	}

	//* Services, Repos & API Handlers
	repos := repository.NewRepositories(db)

	services := services.NewServices(&services.Deps{Repos: repos})
	handlers := transport.NewHandler(services)

	//* HTTP Server
	srv := server.NewServer(&conf.Http, handlers.Init(conf))
	go func() {
		if err := srv.Run(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error occurred while running http server: %s\n", err.Error())
		}
	}()
	logger.Info("Application started on port: " + conf.Http.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	const timeout = 5 * time.Second

	ctx, shutdown := context.WithTimeout(context.Background(), timeout)
	defer shutdown()

	if err := srv.Stop(ctx); err != nil {
		logger.Error("failed to stop server", logger.ErrAttr(err))
	}
}
