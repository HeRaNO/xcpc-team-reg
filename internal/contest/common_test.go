package contest

import (
	"testing"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
)

func testContest() *config.ContestConfig {
	return &config.ContestConfig{
		Name: "测试", StartTime: "2026-01-01 11:00:00", EndTime: "2026-01-01 12:00:00",
		ValidTshirtSize: []string{"S", "M", "3XL"}, SchoolName: []string{"甲", "乙"},
	}
}

func TestRegistrationBoundaries(t *testing.T) {
	if err := Init(testContest()); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 11, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	for _, tc := range []struct {
		at            time.Time
		before, after bool
	}{
		{start.Add(-time.Nanosecond), true, false},
		{start, false, false},
		{start.Add(time.Nanosecond), false, false},
		{end.Add(-time.Nanosecond), false, false},
		{end, false, false},
		{end.Add(time.Nanosecond), false, true},
	} {
		if BeforeRegTime(tc.at) != tc.before || AfterRegTime(tc.at) != tc.after {
			t.Errorf("incorrect time guard at %s", tc.at)
		}
	}
}

func TestStudentNumber(t *testing.T) {
	if err := Init(testContest()); err != nil {
		t.Fatal(err)
	}
	for input, want := range map[string]bool{
		"000000000001": true, "0000000000001": true, "12345678901": false,
		"12345678901234": false, "": false, "12345678901 ": false, "１２３４５６７８９０１２": false,
		"12345678901a": false, "123456789012\n": false,
	} {
		if IsValidStuID(input) != want {
			t.Errorf("unexpected validity for %q", input)
		}
	}
}

func TestConfiguredLists(t *testing.T) {
	conf := testContest()
	if err := Init(conf); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]bool{-1: false, 0: false, 1: true, 2: true, 3: false} {
		if IsValidSchool(id) != want {
			t.Errorf("unexpected school validity for %d", id)
		}
	}
	for size, want := range map[string]bool{"": false, "S": true, "s": false, "M ": false, "3XL": true, "L": false} {
		if IsValidTshirtSize(size) != want {
			t.Errorf("unexpected size validity for %q", size)
		}
	}
	conf.SchoolName = []string{"新"}
	conf.ValidTshirtSize = []string{"L"}
	if err := Init(conf); err != nil {
		t.Fatal(err)
	}
	if IsValidSchool(2) || GetIDSchoolMap()[1] != "新" || IsValidTshirtSize("S") {
		t.Error("stale contest data after reinitialization")
	}
}
