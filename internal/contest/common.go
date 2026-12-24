package contest

import (
	"slices"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func BeforeRegTime(now time.Time) bool {
	return now.Before(startTime)
}

func AfterRegTime(now time.Time) bool {
	return now.After(endTime)
}

func IsValidSchool(id int) bool {
	_, ok := idSchoolMap[id]
	return ok
}

func IsValidStuID(id string) bool {
	return slices.Contains(validStuIDLengths, len(id)) && utils.IsNumber(id)
}

func IsValidTshirtSize(size string) bool {
	return slices.Contains(info.TshirtSize, size)
}

func ContestInfo() model.ContestInfo {
	return info
}

func GetIDSchoolMap() map[int]string {
	return idSchoolMap
}
