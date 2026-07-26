package grpc_test

import (
	"context"
	"errors"
	"log/slog"

	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	appgrpc "github.com/reddawnairsoft/identity-service/internal/gateways/grpc"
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
)

const svcCreatorID = 777

// errStorage stands for a failure of unknown origin, the kind whose message must
// stay inside the process.
var errStorage = errors.New("connection refused")

// directTx runs a unit of work against one roster without a database behind it,
// so that a handler test observes the calls the operation makes rather than the
// transaction that would carry them.
type directTx struct {
	members repository.MemberRepository
}

func (d directTx) Atomic(_ context.Context, work func(repository.MemberRepository) error) error {
	return work(d.members)
}

// newMemberService builds the surface for tests that exercise only the roster.
// A chat store is still supplied because the surface holds one; those tests
// never reach it, and gomock fails them if they do.
func newMemberService(ctrl *gomock.Controller, repo *mock.MockMemberRepository) *appgrpc.IdentityService {
	return newService(repo, mock.NewMockChatRepository(ctrl))
}

func newService(repo *mock.MockMemberRepository, chats *mock.MockChatRepository) *appgrpc.IdentityService {
	log := slog.New(slog.DiscardHandler)

	return appgrpc.NewIdentityService(
		log,
		get.NewUsecase(repo),
		getbycallsign.NewUsecase(repo),
		list.NewUsecase(repo, svcCreatorID),
		register.NewUsecase(directTx{members: repo}, svcCreatorID),
		setrole.NewUsecase(repo, svcCreatorID),
		setreserved.NewUsecase(repo),
		setcallsign.NewUsecase(repo),
		updateprofile.NewUsecase(repo),
		deactivate.NewUsecase(repo, svcCreatorID),
		deactivateall.NewUsecase(repo, svcCreatorID),
		bind.NewUsecase(chats),
		unbind.NewUsecase(chats),
		getbound.NewUsecase(chats),
		setthread.NewUsecase(chats),
		clearthread.NewUsecase(chats),
	)
}
