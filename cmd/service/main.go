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

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	appgrpc "github.com/reddawnairsoft/identity-service/internal/gateways/grpc"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/chat"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/member"
	"github.com/reddawnairsoft/identity-service/internal/pkg/logger"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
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
			newGetMemberUsecase,
			newGetMemberByCallsignUsecase,
			newListMembersUsecase,
			newIdentityService,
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

// newGetMemberUsecase builds the lookup by Telegram identity.
func newGetMemberUsecase(members repository.MemberRepository) *get.Usecase {
	return get.NewUsecase(members)
}

// newGetMemberByCallsignUsecase builds the lookup by call sign.
func newGetMemberByCallsignUsecase(members repository.MemberRepository) *getbycallsign.Usecase {
	return getbycallsign.NewUsecase(members)
}

// newListMembersUsecase builds the listing, carrying the creator identity from
// trusted configuration.
func newListMembersUsecase(members repository.MemberRepository, cfg *config.Config) *list.Usecase {
	return list.NewUsecase(members, cfg.CreatorID)
}

// newIdentityService assembles the gRPC surface over the read usecases.
func newIdentityService(
	log *slog.Logger,
	getMember *get.Usecase,
	getMemberByCallsign *getbycallsign.Usecase,
	listMembers *list.Usecase,
) *appgrpc.IdentityService {
	return appgrpc.NewIdentityService(log, getMember, getMemberByCallsign, listMembers)
}

// newGRPCServer builds the server, exposes health and reflection, and binds its
// listener to the container lifecycle so shutdown drains in-flight calls.
func newGRPCServer(
	lc fx.Lifecycle,
	cfg *config.Config,
	log *slog.Logger,
	svc *appgrpc.IdentityService,
) *grpc.Server {
	server := grpc.NewServer()
	healthServer := health.NewServer()

	identityv1.RegisterIdentityServiceServer(server, svc)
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
