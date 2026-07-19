package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	grpchealth "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/chat"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/member"
	"github.com/reddawnairsoft/identity-service/internal/pkg/logger"
	"github.com/reddawnairsoft/identity-service/pkg/config"
)

func main() {
	fx.New(
		fx.Provide(
			newConfig,
			newLogger,
			newDB,
			newMemberRepository,
			newChatRepository,
			newGRPCServer,
		),
		fx.WithLogger(newFxLogger),
		fx.Invoke(
			func(*grpc.Server) {},
			func(repository.MemberRepository) {},
			func(repository.ChatRepository) {},
		),
	).Run()
}

// newConfig reads the environment-driven settings.
func newConfig() (*config.Config, error) {
	return config.Load()
}

// newLogger builds the structured logger from the configured level.
func newLogger(cfg *config.Config) (*slog.Logger, error) {
	return logger.New(cfg.LogLevel, cfg.ServiceName, cfg.Env)
}

// newFxLogger routes container lifecycle events into the structured logger.
func newFxLogger(log *slog.Logger) fxevent.Logger {
	return &fxevent.SlogLogger{Logger: log}
}

// newDB opens the connection pool and closes it when the process stops. The
// pool is reachable before it is used, so an unreachable database fails the
// start instead of surfacing on the first call.
func newDB(lc fx.Lifecycle, cfg *config.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseDSN)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()

		return nil, fmt.Errorf("reach database: %w", err)
	}

	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			pool.Close()

			return nil
		},
	})

	return pool, nil
}

// newMemberRepository binds the roster port to its PostgreSQL implementation.
func newMemberRepository(db *pgxpool.Pool) repository.MemberRepository {
	return member.NewRepository(db)
}

// newChatRepository binds the bound-chat port to its PostgreSQL implementation.
func newChatRepository(db *pgxpool.Pool) repository.ChatRepository {
	return chat.NewRepository(db)
}

// newGRPCServer builds the server, exposes health and reflection, and binds its
// listener to the container lifecycle so shutdown drains in-flight calls.
func newGRPCServer(lc fx.Lifecycle, cfg *config.Config, log *slog.Logger) *grpc.Server {
	server := grpc.NewServer()
	healthServer := health.NewServer()

	grpchealth.RegisterHealthServer(server, healthServer)
	reflection.Register(server)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			var listenConfig net.ListenConfig

			listener, err := listenConfig.Listen(ctx, "tcp", cfg.GRPCAddress)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", cfg.GRPCAddress, err)
			}

			healthServer.SetServingStatus(cfg.ServiceName, grpchealth.HealthCheckResponse_SERVING)
			log.InfoContext(ctx, "grpc server started", slog.String("address", cfg.GRPCAddress))

			// Serving outlives the start hook, so the cancellation of its context must not reach it.
			serveCtx := context.WithoutCancel(ctx)

			go func() {
				if err := server.Serve(listener); err != nil {
					log.ErrorContext(serveCtx, "grpc server stopped", slog.Any("error", err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			healthServer.SetServingStatus(cfg.ServiceName, grpchealth.HealthCheckResponse_NOT_SERVING)
			log.InfoContext(ctx, "grpc server stopping")
			server.GracefulStop()

			return nil
		},
	})

	return server
}
