package grpc

import (
	"context"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/bind"
	clearthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/clear_thread"
	getbound "github.com/reddawnairsoft/identity-service/internal/usecase/chat/get_bound"
	setthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/set_thread"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/unbind"
)

// BindChat binds the chat the roster answers in.
func (s *IdentityService) BindChat(
	ctx context.Context,
	req *identityv1.BindChatRequest,
) (*identityv1.BindChatResponse, error) {
	resp, err := s.bindChat.Execute(ctx, bind.Request{
		TelegramID: req.GetTelegramId(),
		ChatType:   req.GetChatType(),
		Title:      req.GetTitle(),
	})
	if err != nil {
		return nil, s.fail(ctx, "bind chat", err)
	}

	return &identityv1.BindChatResponse{Chat: chatToProto(resp.Chat)}, nil
}

// UnbindChat releases the binding and reports how many chats it touched.
func (s *IdentityService) UnbindChat(
	ctx context.Context,
	_ *identityv1.UnbindChatRequest,
) (*identityv1.UnbindChatResponse, error) {
	resp, err := s.unbindChat.Execute(ctx, unbind.Request{})
	if err != nil {
		return nil, s.fail(ctx, "unbind chat", err)
	}

	return &identityv1.UnbindChatResponse{UnboundCount: resp.Count}, nil
}

// GetBoundChat returns the bound chat.
func (s *IdentityService) GetBoundChat(
	ctx context.Context,
	_ *identityv1.GetBoundChatRequest,
) (*identityv1.GetBoundChatResponse, error) {
	resp, err := s.getBoundChat.Execute(ctx, getbound.Request{})
	if err != nil {
		return nil, s.fail(ctx, "get bound chat", err)
	}

	return &identityv1.GetBoundChatResponse{Chat: chatToProto(resp.Chat)}, nil
}

// SetThread stores the topic thread to post into.
func (s *IdentityService) SetThread(
	ctx context.Context,
	req *identityv1.SetThreadRequest,
) (*identityv1.SetThreadResponse, error) {
	resp, err := s.setThread.Execute(ctx, setthread.Request{ThreadID: req.GetThreadId()})
	if err != nil {
		return nil, s.fail(ctx, "set thread", err)
	}

	return &identityv1.SetThreadResponse{Chat: chatToProto(resp.Chat)}, nil
}

// ClearThread drops the stored topic thread.
func (s *IdentityService) ClearThread(
	ctx context.Context,
	_ *identityv1.ClearThreadRequest,
) (*identityv1.ClearThreadResponse, error) {
	resp, err := s.clearThread.Execute(ctx, clearthread.Request{})
	if err != nil {
		return nil, s.fail(ctx, "clear thread", err)
	}

	return &identityv1.ClearThreadResponse{Chat: chatToProto(resp.Chat)}, nil
}
