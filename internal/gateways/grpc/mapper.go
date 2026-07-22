package grpc

import (
	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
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
