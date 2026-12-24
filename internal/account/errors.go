package account

import (
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

var (
	errDataInconsistent   = berrors.New(berrors.ErrInternal, "data inconsistent")
	errInternal           = berrors.New(berrors.ErrInternal, "internal error")
	errWrongPasswd        = berrors.New(berrors.ErrWrongInfo, "wrong password")
	errNoMethod           = berrors.New(berrors.ErrWrongInfo, "should choose one method")
	errNoUserRec          = berrors.New(berrors.ErrWrongInfo, "no such user")
	errInvalidTshirtSize  = berrors.New(berrors.ErrWrongInfo, "invalid t-shirt size")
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
	errInvalidAction      = berrors.New(berrors.ErrWrongInfo, "invalid action")
	errNoRegisterRecord   = berrors.New(berrors.ErrWrongInfo, "email hasn't been registered")
)
