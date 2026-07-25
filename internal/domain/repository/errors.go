package repository

import "errors"

// Failures a roster or chat store reports. They belong to the port rather than
// to any implementation, so that storage may be replaced without the layers
// above learning a new vocabulary.
var (
	// ErrMemberNotFound reports that no member matches the given identity.
	ErrMemberNotFound = errors.New("member not found")
	// ErrMemberStateChanged reports a write whose own condition no longer held:
	// the member left the state the decision had been made on.
	ErrMemberStateChanged = errors.New("member state changed since it was read")
	// ErrCallsignTaken reports a call sign already held by another member.
	ErrCallsignTaken = errors.New("callsign is taken")
	// ErrChatAlreadyBound reports a binding attempt while another chat is bound.
	ErrChatAlreadyBound = errors.New("chat is already bound")
	// ErrChatNotBound reports an operation that requires a bound chat.
	ErrChatNotBound = errors.New("chat is not bound")
)
