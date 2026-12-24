package handlers

import (
	"strings"
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
)

func TestMailboxValidation(t *testing.T) {
	for _, tc := range []struct {
		address string
		want    berrors.Berror
	}{
		{"user+tag@example.invalid", nil},
		{"Name <user@example.invalid>", errInvalidEmail},
		{"a@example.invalid,b@example.invalid", errInvalidEmail},
		{" user@example.invalid", errInvalidEmail},
		{strings.Repeat("甲", 21) + "a@example.invalid", nil},
		{strings.Repeat("甲", 21) + "ab@example.invalid", errLocalPartTooLong},
		{"user@" + strings.Repeat("a", 63) + ".invalid", nil},
		{"user@" + strings.Repeat("a", 64) + ".invalid", errDomainLabelTooLong},
	} {
		got, err := resolveEmail(nil, &tc.address)
		if err != tc.want || (err == nil && got != tc.address) {
			t.Errorf("resolveEmail(%q) = %q, %v, want error %v", tc.address, got, err, tc.want)
		}
	}
}

func TestPasswordValidation(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  berrors.Berror
	}{
		{"", errEmptyPassword},
		{"　 \t", errEmptyPassword},
		{" test ", nil},
		{strings.Repeat("🐼", 64), nil},
		{strings.Repeat("🐼", 65), errPasswordTooLong},
	} {
		if got := validatePassword(tc.input); got != tc.want {
			t.Errorf("validatePassword returned %v, want %v", got, tc.want)
		}
	}
}
