package clear_thread

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase drops the stored topic thread.
type Usecase struct {
	chats repository.ChatRepository
}

// NewUsecase builds the thread reset over the chat store.
func NewUsecase(chats repository.ChatRepository) *Usecase {
	return &Usecase{chats: chats}
}

// Execute drops the thread, after which posts go to the chat itself. The store
// answers that no chat is bound when there is nothing to hold a thread, and that
// answer travels outward unchanged.
func (u *Usecase) Execute(ctx context.Context, _ Request) (Response, error) {
	updated, err := u.chats.ClearThread(ctx)
	if err != nil {
		return Response{}, err
	}

	return Response{Chat: updated}, nil
}
