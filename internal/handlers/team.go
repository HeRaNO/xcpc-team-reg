package handlers

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

func validateName(name string) bool {
	n := utf8.RuneCountInString(name)
	return n >= 1 && n <= contest.MaxNameLength
}

func normalizeTeamFields(req *model.TeamInfoModifyReq) berrors.Berror {
	if req.TeamName != nil {
		*req.TeamName = strings.TrimSpace(*req.TeamName)
		if !validateName(*req.TeamName) {
			return errInvalidTeamName
		}
	}
	if req.TeamAffiliation != nil {
		*req.TeamAffiliation = strings.TrimSpace(*req.TeamAffiliation)
		if !validateName(*req.TeamAffiliation) {
			return errInvalidAffiName
		}
	}
	return nil
}

func currentTeamID(ctx context.Context, c *app.RequestContext) (int64, berrors.Berror) {
	uid, err := getUID(c)
	if err != nil {
		return 0, errInternal
	}
	tid, err := rdb.GetUserTeamID(ctx, uid)
	if err != nil {
		return 0, err
	}
	if tid == 0 {
		return 0, errNotInTeam
	}
	return tid, nil
}

func GetTeamInfo(ctx context.Context, c *app.RequestContext) {
	tid, err := currentTeamID(ctx, c)
	if err != nil {
		fail(c, err)
		return
	}
	info, err := rdb.GetTeamInfoByTeamID(ctx, tid)
	respond(c, info, err)
}

func ModifyTeamInfo(ctx context.Context, c *app.RequestContext) {
	var req model.TeamInfoModifyReq
	if !bindRequest(c, &req) {
		return
	}
	tid, err := currentTeamID(ctx, c)
	if err != nil {
		fail(c, err)
		return
	}
	if err := normalizeTeamFields(&req); err != nil {
		fail(c, err)
		return
	}
	respond(c, "ok", rdb.ModifyTeamInfoByTeamID(ctx, tid, &req))
}
