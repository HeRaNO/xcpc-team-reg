package contest

import (
	"fmt"
	"slices"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

var (
	info               model.ContestInfo
	startTime, endTime time.Time
	idSchoolMap        map[int]string
)

func Init(conf *config.ContestConfig) error {
	if conf == nil {
		return fmt.Errorf("missing Contest configuration")
	}
	start, err := time.ParseInLocation(time.DateTime, conf.StartTime, time.Local)
	if err != nil {
		return fmt.Errorf("cannot parse start time: %w", err)
	}
	end, err := time.ParseInLocation(time.DateTime, conf.EndTime, time.Local)
	if err != nil {
		return fmt.Errorf("cannot parse end time: %w", err)
	}
	if !start.Before(end) {
		return fmt.Errorf("contest start time is not before contest end time")
	}
	info = model.ContestInfo{
		Name:       conf.Name,
		Note:       conf.Note,
		StartTime:  conf.StartTime,
		EndTime:    conf.EndTime,
		TshirtSize: slices.Clone(conf.ValidTshirtSize),
	}
	startTime, endTime = start, end
	idSchoolMap = make(map[int]string, len(conf.SchoolName))
	for i, name := range conf.SchoolName {
		idSchoolMap[i+1] = name
	}
	return nil
}
