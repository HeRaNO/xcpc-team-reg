package handlers

import (
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

var (
	errDataInconsistent   = berrors.New(berrors.ErrInternal, "data inconsistent")
	errInternal           = berrors.New(berrors.ErrInternal, "internal error")
	errInvalidCookies     = berrors.New(berrors.ErrInternal, "invalid cookies")
	errWrongPasswd        = berrors.New(berrors.ErrWrongInfo, "wrong password")
	errWrongReqFmt        = berrors.New(berrors.ErrWrongInfo, "wrong request format")
	errNoMethod           = berrors.New(berrors.ErrWrongInfo, "should choose one method")
	errNoUserRec          = berrors.New(berrors.ErrWrongInfo, "no such user")
	errInvalidTshirtSiz   = berrors.New(berrors.ErrWrongInfo, "invalid t-shirt size")
	errInvalidSchoolID    = berrors.New(berrors.ErrWrongInfo, "invalid school id")
	errEmptyName          = berrors.New(berrors.ErrWrongInfo, "name cannot be empty")
	errNameTooLong        = berrors.New(berrors.ErrWrongInfo, fmt.Sprintf("name cannot exceed %d characters", model.MaxUserNameLength))
	errInvalidEmail       = berrors.New(berrors.ErrWrongInfo, "invalid email address")
	errEmailTooLong       = berrors.New(berrors.ErrWrongInfo, fmt.Sprintf("email cannot exceed %d bytes", model.MaxEmailBytes))
	errLocalPartTooLong   = berrors.New(berrors.ErrWrongInfo, fmt.Sprintf("email local part cannot exceed %d bytes", model.MaxEmailLocalPartBytes))
	errDomainLabelTooLong = berrors.New(berrors.ErrWrongInfo, fmt.Sprintf("domain label cannot exceed %d bytes", model.MaxDomainLabelBytes))
	errEmptyPassword      = berrors.New(berrors.ErrWrongInfo, "password cannot be empty")
	errPasswordTooLong    = berrors.New(berrors.ErrWrongInfo, fmt.Sprintf("password cannot exceed %d characters", model.MaxPasswordLength))
	errInvalidStuID       = berrors.New(berrors.ErrWrongInfo, "invalid student id")
	errAlreadyRegistered  = berrors.New(berrors.ErrWrongInfo, "email has already been registered")
	errNotInTeam          = berrors.New(berrors.ErrWrongInfo, "user hasn't joined a team")
	errInTeam             = berrors.New(berrors.ErrWrongInfo, "user has already joined in a team")
	errEmptyTeamName      = berrors.New(berrors.ErrWrongInfo, "team name should not be empty")
	errInvalidTeamName    = berrors.New(berrors.ErrWrongInfo, "team name too long or too short")
	errEmptyAffiName      = berrors.New(berrors.ErrWrongInfo, "affiliation name should not be empty")
	errInvalidAffiName    = berrors.New(berrors.ErrWrongInfo, "affiliation name too long or too short")
	errInvalidTeamID      = berrors.New(berrors.ErrWrongInfo, "invalid team id")
	errInvalidInviteToken = berrors.New(berrors.ErrWrongInfo, "invalid invite token")
	errCannotJoin         = berrors.New(berrors.ErrWrongInfo, "cannot join in the team")
)
