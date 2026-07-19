package domain

import "errors"

var (
	// ErrMemberNotFound reports that no member matches the given identity.
	ErrMemberNotFound = errors.New("member not found")
	// ErrMemberInactive reports an operation that only applies to active members.
	ErrMemberInactive = errors.New("member is inactive")
	// ErrCallsignTaken reports a call sign already held by another member.
	ErrCallsignTaken = errors.New("callsign is taken")
	// ErrCallsignChangeNotAllowed reports an attempt to rename through registration.
	ErrCallsignChangeNotAllowed = errors.New("callsign change is not allowed here")
	// ErrCannotChangeCreator reports an attempt to alter the owner of the service.
	ErrCannotChangeCreator = errors.New("creator cannot be changed")
	// ErrCannotAssignCreator reports an attempt to grant full control through the registry.
	ErrCannotAssignCreator = errors.New("creator role cannot be assigned")
	// ErrChatAlreadyBound reports a binding attempt while another chat is bound.
	ErrChatAlreadyBound = errors.New("chat is already bound")
	// ErrChatNotBound reports an operation that requires a bound chat.
	ErrChatNotBound = errors.New("chat is not bound")
)
