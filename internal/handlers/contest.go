package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/cloudwego/hertz/pkg/app"
)

func GetContestInfo(ctx context.Context, c *app.RequestContext) {
	respond(c, contest.ContestInfo(), nil)
}
