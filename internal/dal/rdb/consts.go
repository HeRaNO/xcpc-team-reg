package rdb

import "github.com/HeRaNO/xcpc-team-reg/internal/berrors"

const (
	tableAuthInfo = "t_auth"
	tableTeamInfo = "t_team"
	tableUserInfo = "t_user"
)

var (
	errDB             = berrors.New(berrors.ErrInternal, "database error")
	errDuplicatedName = berrors.New(berrors.ErrWrongInfo, "team name has already been used")
	errDuplicatedUser = berrors.New(berrors.ErrWrongInfo, "email has already been registered")
	errTeamFull       = berrors.New(berrors.ErrWrongInfo, "cannot join in the team")
	errAlreadyInTeam  = berrors.New(berrors.ErrWrongInfo, "user has already joined in a team")
	errNoTeamRecord   = berrors.New(berrors.ErrWrongInfo, "no team record")
	errNoUserRecord   = berrors.New(berrors.ErrWrongInfo, "no user record")
	errNotInATeam     = berrors.New(berrors.ErrWrongInfo, "user is not in a team")
)
