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
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/tx"
	"github.com/reddawnairsoft/identity-service/internal/pkg/logger"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/bind"
	clearthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/clear_thread"
	getbound "github.com/reddawnairsoft/identity-service/internal/usecase/chat/get_bound"
	setthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/set_thread"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/unbind"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate"
	deactivateall "github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate_all"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setcallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_callsign"
	setreserved "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_reserved"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
	updateprofile "github.com/reddawnairsoft/identity-service/internal/usecase/member/update_profile"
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
			newTxManager,
			newGetMemberUsecase,
			newGetMemberByCallsignUsecase,
			newListMembersUsecase,
			newRegisterMemberUsecase,
			newSetRoleUsecase,
			newSetReservedUsecase,
			newSetCallsignUsecase,
			newUpdateProfileUsecase,
			newDeactivateMemberUsecase,
			newDeactivateAllMembersUsecase,
			newBindChatUsecase,
			newUnbindChatUsecase,
			newGetBoundChatUsecase,
			newSetThreadUsecase,
			newClearThreadUsecase,
			newIdentityService,
			newGRPCServer,
		),
		fx.WithLogger(newFxLogger),
		fx.Invoke(
			func(*grpc.Server) {},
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

// newTxManager binds the unit-of-work port to its PostgreSQL implementation.
func newTxManager(db *pgxpool.Pool) repository.TxManager {
	return tx.NewManager(db)
}

// newRegisterMemberUsecase builds the registration, carrying the owner identity
// from trusted configuration.
func newRegisterMemberUsecase(manager repository.TxManager, cfg *config.Config) *register.Usecase {
	return register.NewUsecase(manager, cfg.CreatorID)
}

// newSetRoleUsecase builds the level change, carrying the owner identity from
// trusted configuration.
func newSetRoleUsecase(members repository.MemberRepository, cfg *config.Config) *setrole.Usecase {
	return setrole.NewUsecase(members, cfg.CreatorID)
}

// newSetReservedUsecase builds the exemption change.
func newSetReservedUsecase(members repository.MemberRepository) *setreserved.Usecase {
	return setreserved.NewUsecase(members)
}

// newSetCallsignUsecase builds the renaming.
func newSetCallsignUsecase(members repository.MemberRepository) *setcallsign.Usecase {
	return setcallsign.NewUsecase(members)
}

// newUpdateProfileUsecase builds the profile refresh.
func newUpdateProfileUsecase(members repository.MemberRepository) *updateprofile.Usecase {
	return updateprofile.NewUsecase(members)
}

// newDeactivateMemberUsecase builds the removal, carrying the owner identity
// from trusted configuration.
func newDeactivateMemberUsecase(members repository.MemberRepository, cfg *config.Config) *deactivate.Usecase {
	return deactivate.NewUsecase(members, cfg.CreatorID)
}

// newDeactivateAllMembersUsecase builds the roster reset, carrying the owner
// identity from trusted configuration.
func newDeactivateAllMembersUsecase(
	members repository.MemberRepository,
	cfg *config.Config,
) *deactivateall.Usecase {
	return deactivateall.NewUsecase(members, cfg.CreatorID)
}

// newBindChatUsecase builds the binding.
func newBindChatUsecase(chats repository.ChatRepository) *bind.Usecase {
	return bind.NewUsecase(chats)
}

// newUnbindChatUsecase builds the release.
func newUnbindChatUsecase(chats repository.ChatRepository) *unbind.Usecase {
	return unbind.NewUsecase(chats)
}

// newGetBoundChatUsecase builds the lookup of the bound chat.
func newGetBoundChatUsecase(chats repository.ChatRepository) *getbound.Usecase {
	return getbound.NewUsecase(chats)
}

// newSetThreadUsecase builds the thread change.
func newSetThreadUsecase(chats repository.ChatRepository) *setthread.Usecase {
	return setthread.NewUsecase(chats)
}

// newClearThreadUsecase builds the thread reset.
func newClearThreadUsecase(chats repository.ChatRepository) *clearthread.Usecase {
	return clearthread.NewUsecase(chats)
}

// newIdentityService assembles the gRPC surface over the roster and the chat.
func newIdentityService(
	log *slog.Logger,
	getMember *get.Usecase,
	getMemberByCallsign *getbycallsign.Usecase,
	listMembers *list.Usecase,
	registerMember *register.Usecase,
	setRole *setrole.Usecase,
	setReserved *setreserved.Usecase,
	setCallsign *setcallsign.Usecase,
	updateProfile *updateprofile.Usecase,
	deactivateMember *deactivate.Usecase,
	deactivateAll *deactivateall.Usecase,
	bindChat *bind.Usecase,
	unbindChat *unbind.Usecase,
	getBoundChat *getbound.Usecase,
	setThread *setthread.Usecase,
	clearThread *clearthread.Usecase,
) *appgrpc.IdentityService {
	return appgrpc.NewIdentityService(
		log,
		getMember,
		getMemberByCallsign,
		listMembers,
		registerMember,
		setRole,
		setReserved,
		setCallsign,
		updateProfile,
		deactivateMember,
		deactivateAll,
		bindChat,
		unbindChat,
		getBoundChat,
		setThread,
		clearThread,
	)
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
