package handlers

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func validateUserName(name string) berrors.Berror {
	if name == "" {
		return errEmptyName
	}
	if utf8.RuneCountInString(name) > model.MaxUserNameLength {
		return errNameTooLong
	}
	return nil
}

func resolveEmail(stuID, address *string) (string, berrors.Berror) {
	if stuID != nil {
		if !contest.IsValidStuID(stuID) {
			return "", errInvalidStuID
		}
		return email.MakeStuEmail(stuID), nil
	}
	if address == nil {
		return "", errNoMethod
	}
	if len(*address) > model.MaxEmailBytes {
		return "", errEmailTooLong
	}
	// A login address must be a single mailbox without a display name.
	parsed, err := mail.ParseAddress(*address)
	if err != nil || parsed.Address != *address {
		return "", errInvalidEmail
	}
	at := strings.LastIndexByte(*address, '@')
	if at > model.MaxEmailLocalPartBytes {
		return "", errLocalPartTooLong
	}
	for label := range strings.SplitSeq((*address)[at+1:], ".") {
		if len(label) > model.MaxDomainLabelBytes {
			return "", errDomainLabelTooLong
		}
	}
	return *address, nil
}

func validatePassword(token string) berrors.Berror {
	if strings.TrimSpace(token) == "" {
		return errEmptyPassword
	}
	if utf8.RuneCountInString(token) > model.MaxPasswordLength {
		return errPasswordTooLong
	}
	return nil
}
