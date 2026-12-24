package main

import (
	"context"
	"flag"
	"fmt"
	"html/template"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"golang.org/x/time/rate"
)

const (
	maxEmailPerSecond = 15
	maxEmailWorkers   = 100
)

type notification struct {
	user *model.User
	team *model.Team
}

func main() {
	path := flag.String("c", "./configs/conf.yaml", "path to the configuration file")
	subject := flag.String("s", "【通知】校赛初赛相关信息", "the subject of account email")
	var retryIDs map[int64]bool
	flag.Func("retry-ids", "send only to these comma-separated user IDs from a failed batch", func(value string) error {
		if retryIDs != nil {
			return fmt.Errorf("specify -retry-ids only once")
		}
		var err error
		retryIDs, err = parseRetryIDs(value)
		return err
	})
	flag.Parse()
	if flag.NArg() != 0 {
		hlog.Fatal("unexpected positional arguments")
	}
	conf, err := config.Load(*path)
	if err != nil {
		hlog.Fatal(err)
	}
	if err := contest.Init(conf.Contest); err != nil {
		hlog.Fatal(err)
	}
	if err := rdb.Init(conf.RDB); err != nil {
		hlog.Fatal(err)
	}

	tmpl, err := template.ParseFiles("./configs/email-account.tmpl")
	if err != nil {
		hlog.Fatalf("cannot parse email template file, err: %s", err.Error())
	}

	sender, err := email.NewSender(conf.Email, tmpl)
	if err != nil {
		hlog.Fatal(err)
	}
	users, err := rdb.GetAllUsersInTeam()
	if err != nil {
		hlog.Fatalf("cannot get all users, err: %s", err.Error())
	}
	teams, err := rdb.GetAllTeams()
	if err != nil {
		hlog.Fatalf("cannot get all teams, err: %s", err.Error())
	}

	batch, err := prepareNotifications(users, teams, retryIDs)
	if err != nil {
		hlog.Fatalf("no email sent: %s", err)
	}
	failedIDs := sendNotifications(batch, sender, contest.ContestInfo().Name, *subject)
	hlog.Infof("send email finished. total: %d, succeeded: %d, failed: %d, failed id: %v",
		len(batch), len(batch)-len(failedIDs), len(failedIDs), failedIDs)
	if len(failedIDs) != 0 {
		ids := make([]string, len(failedIDs))
		for i, id := range failedIDs {
			ids[i] = strconv.FormatInt(id, 10)
		}
		hlog.Fatalf("account notification failed. To retry only failed users, use -retry-ids %s", strings.Join(ids, ","))
	}
}

// An explicitly empty or malformed retry list must never trigger a full send.
func parseRetryIDs(value string) (map[int64]bool, error) {
	ids := make(map[int64]bool)
	for part := range strings.SplitSeq(value, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("expected a comma-separated list of positive user IDs")
		}
		ids[id] = true
	}
	return ids, nil
}

func prepareNotifications(users []model.User, teams []model.Team, retryIDs map[int64]bool) ([]notification, error) {
	var validator contest.TeamAccountValidator
	byID := make(map[int64]*model.Team, len(teams))
	for i := range teams {
		team := &teams[i]
		if err := validator.Add(team.TeamID, team.TeamAccount, team.TeamPassword); err != nil {
			return nil, err
		}
		byID[team.TeamID] = team
	}

	batch := make([]notification, 0, len(users))
	for i := range users {
		user := &users[i]
		if retryIDs != nil && !retryIDs[user.UserID] {
			continue
		}
		team := byID[user.BelongTeam]
		if team == nil {
			return nil, fmt.Errorf("missing team ID %d for user ID %d", user.BelongTeam, user.UserID)
		}
		batch = append(batch, notification{user, team})
	}
	if retryIDs != nil && len(batch) != len(retryIDs) {
		return nil, fmt.Errorf("one or more retry IDs are not in the current team roster")
	}
	return batch, nil
}

func sendNotifications(batch []notification, sender *email.Sender, contestName, subject string) []int64 {
	ctx := context.Background()
	limiter := rate.NewLimiter(rate.Limit(maxEmailPerSecond), 1)
	jobs := make(chan notification)
	failed := make(chan int64, len(batch))
	var wg sync.WaitGroup
	for range min(maxEmailWorkers, len(batch)) {
		wg.Go(func() {
			for job := range jobs {
				user, team := job.user, job.team
				err := limiter.Wait(ctx)
				if err == nil {
					err = sender.SendAccount(ctx, user.Email, subject, email.Account{
						Name:         user.Name,
						ContestName:  contestName,
						TeamAccount:  team.TeamAccount,
						TeamPassword: team.TeamPassword,
					})
				}
				if err != nil {
					hlog.Errorf("send email error, user_id: %d, err: %s", user.UserID, err)
					failed <- user.UserID
				} else {
					hlog.Infof("send email ok, user_id: %d", user.UserID)
				}
			}
		})
	}
	for _, job := range batch {
		jobs <- job
	}
	close(jobs)
	wg.Wait()
	close(failed)

	failedIDs := make([]int64, 0, len(failed))
	for id := range failed {
		failedIDs = append(failedIDs, id)
	}
	slices.Sort(failedIDs)
	return failedIDs
}
