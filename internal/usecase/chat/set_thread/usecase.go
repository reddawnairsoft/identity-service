package set_thread

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase stores the topic thread to post into.
type Usecase struct {
	chats repository.ChatRepository
}

// NewUsecase builds the thread change over the chat store.
func NewUsecase(chats repository.ChatRepository) *Usecase {
	return &Usecase{chats: chats}
}

// Execute stores the thread. Input that cannot belong to a thread is refused
// before the chat is touched. The store answers that no chat is bound when there
// is nothing to hold a thread, and that answer travels outward unchanged: a
// thread cannot be set until a binding exists.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	if err := model.ValidateThreadID(req.ThreadID); err != nil {
		return Response{}, err
	}

	updated, err := u.chats.SetThread(ctx, req.ThreadID)
	if err != nil {
		return Response{}, err
	}

	return Response{Chat: updated}, nil
}
