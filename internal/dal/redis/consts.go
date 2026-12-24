package redis

import "github.com/HeRaNO/xcpc-team-reg/internal/berrors"

const maxIdle = 10

var (
	errRedis         = berrors.New(berrors.ErrInternal, "redis error")
	errInvalidAction = berrors.New(berrors.ErrWrongInfo, "invalid action")
	errInvalidToken  = berrors.New(berrors.ErrWrongInfo, "invalid token")
	errTooFrequent   = berrors.New(berrors.ErrWrongInfo, "email request too frequent")
)
