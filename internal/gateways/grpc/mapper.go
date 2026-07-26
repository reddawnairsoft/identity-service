package grpc

import (
	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
	updateprofile "github.com/reddawnairsoft/identity-service/internal/usecase/member/update_profile"
)

// memberToProto renders a member for the wire. Times become Unix epoch seconds;
// the qualification expiry stays absent when none was granted. The comparison
// form of the call sign is an internal key and never leaves the service; a
// member who has left carries an empty call sign.
func memberToProto(member model.Member) *identityv1.Member {
	out := &identityv1.Member{
		TelegramId: member.TelegramID,
		Callsign:   member.Callsign.Display(),
		Role:       identityv1.Role(member.Role),
		FirstName:  member.FirstName,
		LastName:   member.LastName,
		Username:   member.Username,
		Active:     member.Active,
		Reserved:   member.Reserved,
		CreatedAt:  member.CreatedAt.Unix(),
		UpdatedAt:  member.UpdatedAt.Unix(),
	}

	if member.QualifiedUntil != nil {
		epoch := member.QualifiedUntil.Unix()
		out.QualifiedUntil = &epoch
	}

	return out
}

// membersToProto renders a listing for the wire, preserving order.
func membersToProto(members []model.Member) []*identityv1.Member {
	out := make([]*identityv1.Member, 0, len(members))
	for i := range members {
		out = append(out, memberToProto(members[i]))
	}

	return out
}

// listRequestFromProto builds a domain listing request from the wire. An
// out-of-range role filter is rejected here rather than carried further.
func listRequestFromProto(req *identityv1.ListMembersRequest) (list.Request, error) {
	out := list.Request{
		Role:           nil,
		Active:         req.Active,
		Reserved:       req.Reserved,
		ExcludeCreator: req.GetExcludeCreator(),
	}

	if req.Role != nil {
		role, err := model.NewRole(int32(req.GetRole()))
		if err != nil {
			return list.Request{}, err
		}

		out.Role = &role
	}

	return out, nil
}

// registerRequestFromProto builds a registration from the wire. The raw call
// sign is carried as given: deriving its forms belongs to the layer that owns
// the rule, not to this boundary.
func registerRequestFromProto(req *identityv1.RegisterMemberRequest) register.Request {
	return register.Request{
		TelegramID: req.GetTelegramId(),
		Callsign:   req.GetCallsign(),
		FirstName:  req.GetFirstName(),
		LastName:   req.GetLastName(),
		Username:   req.GetUsername(),
	}
}

// setRoleRequestFromProto builds a level change from the wire. A number outside
// the defined set is rejected here rather than carried further.
func setRoleRequestFromProto(req *identityv1.SetRoleRequest) (setrole.Request, error) {
	role, err := model.NewRole(int32(req.GetRole()))
	if err != nil {
		return setrole.Request{}, err
	}

	return setrole.Request{TelegramID: req.GetTelegramId(), Role: role}, nil
}

// chatToProto renders the bound chat for the wire. The topic thread stays absent
// when none is stored, because zero would read as a real thread. Whether the
// binding is held is not rendered at all: a released chat is answered with a
// refusal rather than with a row.
func chatToProto(chat model.Chat) *identityv1.Chat {
	out := &identityv1.Chat{
		TelegramId: chat.TelegramID,
		ChatType:   chat.ChatType,
		Title:      chat.Title,
		CreatedAt:  chat.CreatedAt.Unix(),
	}

	if chat.ThreadID != nil {
		thread := *chat.ThreadID
		out.ThreadId = &thread
	}

	return out
}

// updateProfileRequestFromProto builds a profile refresh from the wire.
func updateProfileRequestFromProto(req *identityv1.UpdateProfileRequest) updateprofile.Request {
	return updateprofile.Request{
		TelegramID: req.GetTelegramId(),
		FirstName:  req.GetFirstName(),
		LastName:   req.GetLastName(),
		Username:   req.GetUsername(),
	}
}
