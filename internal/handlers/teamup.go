package handlers

import (
	"context"
	"strconv"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

// Preserve the API's early rejection for members. The conditional write in
// the database decides concurrent requests that both passed this check.
func unassignedUserID(ctx context.Context, c *app.RequestContext) (int64, berrors.Berror) {
	uid, err := getUID(c)
	if err != nil {
		return 0, errInternal
	}
	tid, err := rdb.GetUserTeamID(ctx, uid)
	if err != nil {
		return 0, err
	}
	if tid != 0 {
		return 0, errInTeam
	}
	return uid, nil
}

func CreateTeam(ctx context.Context, c *app.RequestContext) {
	uid, err := unassignedUserID(ctx, c)
	if err != nil {
		fail(c, err)
		return
	}
	var req model.TeamInfoModifyReq
	if !bindRequest(c, &req) {
		return
	}
	if req.TeamName == nil {
		fail(c, errEmptyTeamName)
		return
	}
	if err := normalizeTeamFields(&req); err != nil {
		fail(c, err)
		return
	}
	if req.TeamAffiliation == nil {
		fail(c, errEmptyAffiName)
		return
	}

	tid, token, err := rdb.CreateNewTeam(ctx, uid, &req)
	if err != nil {
		fail(c, err)
		return
	}
	respond(c, model.JoinTeamReq{TeamID: strconv.FormatInt(tid, 10), InviteToken: token}, nil)
}

func JoinTeam(ctx context.Context, c *app.RequestContext) {
	uid, err := unassignedUserID(ctx, c)
	if err != nil {
		fail(c, err)
		return
	}
	var req model.JoinTeamReq
	if !bindRequest(c, &req) {
		return
	}
	tid, parseErr := strconv.ParseInt(req.TeamID, 10, 64)
	if parseErr != nil {
		fail(c, errInvalidTeamID)
		return
	}
	token, err := rdb.GetTeamInviteTokenByTeamID(ctx, tid)
	if err != nil {
		fail(c, err)
		return
	}
	if token != req.InviteToken {
		fail(c, errInvalidInviteToken)
		return
	}

	respond(c, "ok", rdb.UserJoinTeam(ctx, uid, tid))
}

func QuitTeam(ctx context.Context, c *app.RequestContext) {
	uid, err := getUID(c)
	if err != nil {
		fail(c, errInternal)
		return
	}
	respond(c, "ok", rdb.UserQuitTeam(ctx, uid))
}
