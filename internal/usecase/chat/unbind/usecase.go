package unbind

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase releases the binding.
type Usecase struct {
	chats repository.ChatRepository
}

// NewUsecase builds the release over the chat store.
func NewUsecase(chats repository.ChatRepository) *Usecase {
	return &Usecase{chats: chats}
}

// Execute releases the binding and reports how many chats it touched. Zero is a
// success: nothing to release means the aim is already reached, and reporting a
// failure would make a repeated command look like a problem.
func (u *Usecase) Execute(ctx context.Context, _ Request) (Response, error) {
	count, err := u.chats.Unbind(ctx)
	if err != nil {
		return Response{}, err
	}

	return Response{Count: count}, nil
}
