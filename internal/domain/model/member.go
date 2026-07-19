package model

import "time"

// Member is a participant of the roster.
type Member struct {
	TelegramID     int64
	Callsign       Callsign
	Role           Role
	FirstName      string
	LastName       string
	Username       string
	Active         bool
	Reserved       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeactivatedAt  *time.Time
	QualifiedUntil *time.Time
}

// IsQualifiedAt reports whether the participation qualification still holds at
// the given moment.
func (m Member) IsQualifiedAt(moment time.Time) bool {
	return m.QualifiedUntil != nil && m.QualifiedUntil.After(moment)
}

// Profile is the part of a member mirrored from the Telegram account, which the
// person changes outside this registry.
type Profile struct {
	FirstName string
	LastName  string
	Username  string
}
