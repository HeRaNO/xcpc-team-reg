package rdb

import (
	"errors"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

// Keep business errors across transaction boundaries and log database details
// only on the server.
func databaseError(operation string, err error) berrors.Berror {
	if err == nil {
		return nil
	}
	if businessErr, ok := errors.AsType[berrors.Berror](err); ok {
		return businessErr
	}
	hlog.Errorf("%s: %v", operation, err)
	return errDB
}
