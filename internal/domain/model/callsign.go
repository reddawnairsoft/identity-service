package model

import (
	"fmt"
	"unicode"

	"golang.org/x/text/secure/precis"
)

// Callsign is a call sign in its two forms: the one shown to people and the one
// used to decide whether two call signs are the same.
//
// The forms are derived together and kept private, so a value carrying a
// mismatched pair cannot be constructed. The zero value means no call sign is
// held, which is the state of everyone who has left.
type Callsign struct {
	display    string
	normalized string
}

// NewCallsign derives both forms from raw input and rejects what cannot serve
// as an identifier.
//
// Trailing and leading spaces are dropped, interior runs of spaces collapse to
// one, and the comparison form additionally folds letter case, following the
// nickname rules of RFC 8266. Mixing writing systems is refused because
// look-alike letters across alphabets would otherwise yield two call signs that
// read identically.
func NewCallsign(raw string) (Callsign, error) {
	display, err := precis.Nickname.String(raw)
	if err != nil {
		return Callsign{}, fmt.Errorf("%w: %q", ErrInvalidCallsign, raw)
	}

	normalized, err := precis.Nickname.CompareKey(raw)
	if err != nil {
		return Callsign{}, fmt.Errorf("%w: %q", ErrInvalidCallsign, raw)
	}

	if display == "" || normalized == "" {
		return Callsign{}, fmt.Errorf("%w: %q", ErrInvalidCallsign, raw)
	}

	if !isSingleScript(display) {
		return Callsign{}, fmt.Errorf("%w: %q", ErrMixedScriptCallsign, raw)
	}

	return Callsign{display: display, normalized: normalized}, nil
}

// RestoreCallsign rebuilds a call sign from stored forms without deriving them
// again. Values that were accepted once stay readable even if the rules tighten
// later, so this must be used only for data coming out of the registry.
func RestoreCallsign(display, normalized string) Callsign {
	return Callsign{display: display, normalized: normalized}
}

// Display returns the form shown to people, in the letter case it was given.
func (c Callsign) Display() string {
	return c.display
}

// Normalized returns the form that decides whether two call signs are the same.
func (c Callsign) Normalized() string {
	return c.normalized
}

// IsZero reports whether no call sign is held.
func (c Callsign) IsZero() bool {
	return c.normalized == ""
}

// isSingleScript reports whether every letter comes from one writing system.
// Digits, punctuation and spaces carry no script of their own and are ignored,
// as are combining marks, which inherit the script of the letter they follow.
func isSingleScript(s string) bool {
	found := ""

	for _, r := range s {
		if unicode.Is(unicode.Common, r) || unicode.Is(unicode.Inherited, r) {
			continue
		}

		script := scriptOf(r)
		if script == "" {
			continue
		}

		if found == "" {
			found = script

			continue
		}

		if found != script {
			return false
		}
	}

	return true
}

// scriptOf names the writing system a rune belongs to, or an empty string when
// it belongs to none.
func scriptOf(r rune) string {
	for name, table := range unicode.Scripts {
		if unicode.Is(table, r) {
			return name
		}
	}

	return ""
}
