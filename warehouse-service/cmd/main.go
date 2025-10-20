package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	fromproto "github.com/YakovlevIgA/authService/protos/gen/proto"
	"github.com/wb-go/wbf/config"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/zlog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"seventhOne/cmd/buildCFG"
	"seventhOne/internal/api"
	"seventhOne/internal/repo"
	"seventhOne/internal/service"
)

func main() {
	zlog.Init()
	log := zlog.Logger
	log.Info().Msg("Hello from zlog")

	// --- Load config ---
	cfg := config.New()
	if err := cfg.Load("config.yaml", "", "'"); err != nil {
		log.Fatal().Msgf("failed to load configuration: %v", err)
	}
	serverCfg, err := buildCFG.BuildServerConfig(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to build server config")
	}
	port := serverCfg.Port

	// --- DB connection ---
	masterDSN, slaveDSNs, poolOptions, err := buildCFG.BuildDBConfig(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to build DB config")
	}
	db, err := dbpg.New(masterDSN, slaveDSNs, poolOptions)
	if err != nil {
		log.Fatal().Msgf("failed to connect to DB: %v", err)
	}
	if err := db.Master.Ping(); err != nil {
		log.Fatal().Msgf("DB ping failed: %v", err)
	}
	log.Info().Msg("Database connected successfully")

	repository, err := repo.NewRepository(db, &log)
	if err != nil {
		log.Fatal().Msgf("failed to initialize repository: %v", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal().Err(err).Msg("cannot get working directory")
	}
	migrationPath := filepath.Join(cwd, "migrations/postgres")
	if err := repository.MigrateUp(migrationPath); err != nil {
		log.Fatal().Err(err).Msg("migration failed")
	}
	log.Info().Msg("Migrations applied successfully")

	// --- gRPC auth client ---
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	authConn, err := grpc.DialContext(
		ctx,
		"auth-service:50051", // адрес auth-сервиса
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to authService")
	}
	defer authConn.Close()
	authClient := fromproto.NewAuthServiceClient(authConn)

	// --- Service and API setup ---
	serviceInstance := service.NewService(repository, &log)
	app := api.NewRouters(&api.Routers{
		Service:    serviceInstance,
		AuthClient: authClient,
	})

	// --- Start server ---
	serverErrChan := make(chan error, 1)
	go func() {
		log.Info().Msgf("Starting server on %s", port)
		if err := app.Run(":" + port); err != nil {
			serverErrChan <- fmt.Errorf("failed to start server: %w", err)
		}
	}()

	// --- Graceful shutdown ---
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-signalChan:
		log.Info().Msgf("Received signal %s. Shutting down...", sig)
	case err := <-serverErrChan:
		log.Error().Msgf("Server error: %v", err)
	}

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	log.Info().Msg("Rolling back migrations...")
	if err := repository.MigrateDown(migrationPath); err != nil {
		log.Error().Msgf("failed to rollback migrations: %v", err)
	} else {
		log.Info().Msg("Migrations rolled back successfully")
	}

	if closer, ok := interface{}(repository).(interface{ Close(context.Context) error }); ok {
		if err := closer.Close(ctxShutdown); err != nil {
			log.Error().Err(err).Msg("failed to close repository")
		}
	}

	log.Info().Msg("Shutdown complete")
}
