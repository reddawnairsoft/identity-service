// Package main assembles the dependency graph and runs the process.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	grpchealth "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/reddawnairsoft/identity-service/internal/pkg/logger"
	"github.com/reddawnairsoft/identity-service/pkg/config"
)

func main() {
	fx.New(
		fx.Provide(
			newConfig,
			newLogger,
			newGRPCServer,
		),
		fx.WithLogger(newFxLogger),
		fx.Invoke(func(*grpc.Server) {}),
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
