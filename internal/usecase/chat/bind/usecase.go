package bind

import (
	"context"
	"errors"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase binds the chat the roster answers in.
type Usecase struct {
	chats repository.ChatRepository
}

// NewUsecase builds the binding over the chat store.
func NewUsecase(chats repository.ChatRepository) *Usecase {
	return &Usecase{chats: chats}
}

// Execute stores the binding. Nothing bound means the chat is written, which
// also covers a return after a release. The chat already bound keeps the
// binding: repeating it refreshes the fields the chat itself changed, and the
// topic thread survives because it belongs to that same chat. Another chat is
// refused, because releasing the current one is a separate act.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	at := time.Now()

	existing, err := u.chats.GetBound(ctx)

	switch {
	case errors.Is(err, repository.ErrChatNotBound):
		bound, bindErr := u.chats.Bind(ctx, model.Chat{
			TelegramID: req.TelegramID,
			ChatType:   req.ChatType,
			Title:      req.Title,
		}, at)
		if bindErr != nil {
			return Response{}, bindErr
		}

		return Response{Chat: bound}, nil
	case err != nil:
		return Response{}, err
	case existing.TelegramID == req.TelegramID:
		refreshed, updateErr := u.chats.UpdateDetails(ctx, req.ChatType, req.Title)
		if updateErr != nil {
			return Response{}, updateErr
		}

		// The refresh carries no condition of its own, so a release that landed
		// between the read and the write leaves a row that is no longer bound.
		// Answering with it would report a binding that does not hold.
		if !refreshed.Active {
			return Response{}, repository.ErrChatNotBound
		}

		return Response{Chat: refreshed}, nil
	default:
		return Response{}, ErrChatAlreadyBound
	}
}
