package account

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

// Registration, login and password reset share the same input contract.
// A zero user ID means the address is available for registration.
func lookupAccount(ctx context.Context, stuID, address *string, password string) (string, int64, berrors.Berror) {
	mailbox, err := resolveEmail(stuID, address)
	if err != nil {
		return "", 0, err
	}
	if err := validatePassword(password); err != nil {
		return "", 0, err
	}
	uid, err := GetUserIDByEmail(ctx, mailbox)
	return mailbox, uid, err
}

func Authenticate(ctx context.Context, req *model.UserLoginReq) (int64, berrors.Berror) {
	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		return 0, err
	}
	if uid == 0 {
		return 0, errNoUserRec
	}
	info, err := rdb.GetAuthInfo(ctx, uid)
	if err != nil {
		return 0, err
	}
	if info.Email != mailbox {
		hlog.Errorf("user ID %d does not match the cached account", uid)
		return 0, errDataInconsistent
	}
	if !utils.ValidatePassword(info.Pwd, req.PwdToken) {
		return 0, errWrongPasswd
	}
	return uid, nil
}

func Register(ctx context.Context, req *model.UserRegisterReq) berrors.Berror {
	if err := normalizeProfile(&req.Name, &req.School, &req.Tshirt); err != nil {
		return err
	}
	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		return err
	}
	if uid != 0 {
		return errAlreadyRegistered
	}
	if req.Action != registerAction {
		return errInvalidAction
	}
	hash, err := verifiedPasswordHash(ctx, mailbox, req.EmailToken, registerAction, req.PwdToken)
	if err != nil {
		return err
	}

	user := model.User{Name: req.Name, School: req.School, Email: mailbox, Tshirt: req.Tshirt}
	if req.StuID != nil {
		user.StuID = *req.StuID
		user.IsUESTCStu = 1
	}
	return CreateNewUser(ctx, &user, hash)
}

func ResetPassword(ctx context.Context, req *model.UserResetPwdReq) berrors.Berror {
	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		return err
	}
	if uid == 0 {
		return errNoUserRec
	}
	if req.Action != resetAction {
		return errInvalidAction
	}
	hash, err := verifiedPasswordHash(ctx, mailbox, req.EmailToken, resetAction, req.PwdToken)
	if err != nil {
		return err
	}
	return rdb.ResetUserPwd(ctx, uid, hash)
}

// All correctable input errors must be handled before consuming the code.
func verifiedPasswordHash(ctx context.Context, mailbox, token, action, password string) (string, berrors.Berror) {
	if err := redis.ConsumeEmailToken(ctx, mailbox, token, action); err != nil {
		return "", err
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		hlog.Errorf("hash password: %v", err)
		return "", errInternal
	}
	return hash, nil
}

func UpdateProfile(ctx context.Context, uid int64, req *model.UserInfoModifyReq) berrors.Berror {
	if err := normalizeProfile(req.Name, req.School, req.Tshirt); err != nil {
		return err
	}
	return rdb.ModifyUserInfoByID(ctx, uid, req)
}
