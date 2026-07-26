package model

import "errors"

var (
	// ErrInvalidCallsign reports input that cannot serve as a call sign.
	ErrInvalidCallsign = errors.New("invalid callsign")
	// ErrMixedScriptCallsign reports a call sign mixing several writing systems.
	ErrMixedScriptCallsign = errors.New("callsign mixes several scripts")
	// ErrInvalidRole reports a number outside the defined access levels.
	ErrInvalidRole = errors.New("invalid role")
	// ErrMemberInactive reports an operation that only applies to active members.
	ErrMemberInactive = errors.New("member is inactive")
	// ErrInvalidThreadID reports a topic thread identifier that cannot belong to
	// any thread.
	ErrInvalidThreadID = errors.New("invalid thread id")
)
