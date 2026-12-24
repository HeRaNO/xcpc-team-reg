package handlers

import "github.com/HeRaNO/xcpc-team-reg/internal/berrors"

var (
	errInternal           = berrors.New(berrors.ErrInternal, "internal error")
	errInvalidCookies     = berrors.New(berrors.ErrInternal, "invalid cookies")
	errWrongReqFmt        = berrors.New(berrors.ErrWrongInfo, "wrong request format")
	errNotInTeam          = berrors.New(berrors.ErrWrongInfo, "user hasn't joined a team")
	errInTeam             = berrors.New(berrors.ErrWrongInfo, "user has already joined in a team")
	errEmptyTeamName      = berrors.New(berrors.ErrWrongInfo, "team name should not be empty")
	errInvalidTeamName    = berrors.New(berrors.ErrWrongInfo, "team name too long or too short")
	errEmptyAffiName      = berrors.New(berrors.ErrWrongInfo, "affiliation name should not be empty")
	errInvalidAffiName    = berrors.New(berrors.ErrWrongInfo, "affiliation name too long or too short")
	errInvalidTeamID      = berrors.New(berrors.ErrWrongInfo, "invalid team id")
	errInvalidInviteToken = berrors.New(berrors.ErrWrongInfo, "invalid invite token")
)
