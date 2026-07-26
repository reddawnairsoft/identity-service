package get_bound

import (
	"context"
	"errors"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase reads the bound chat.
type Usecase struct {
	chats repository.ChatRepository
}

// NewUsecase builds the lookup over the chat store.
func NewUsecase(chats repository.ChatRepository) *Usecase {
	return &Usecase{chats: chats}
}

// Execute returns the bound chat. Absence is answered with this package's own
// refusal rather than the store's: reading something that is not there and
// writing to something that must be there are different facts, and they leave
// the service with different codes. The store's error is not wrapped, so the two
// stay distinguishable by identity rather than by the order they are checked in.
func (u *Usecase) Execute(ctx context.Context, _ Request) (Response, error) {
	bound, err := u.chats.GetBound(ctx)
	if errors.Is(err, repository.ErrChatNotBound) {
		return Response{}, ErrChatNotBound
	}

	if err != nil {
		return Response{}, err
	}

	return Response{Chat: bound}, nil
}
