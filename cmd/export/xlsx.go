package main

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

var heading = []string{
	"编号",
	"队伍名称",
	"队伍组织",
	"是否为本校队伍",
	"队员 1 姓名",
	"队员 1 学院",
	"队员 1 学号",
	"队员 1 T 恤尺码",
	"队员 2 姓名",
	"队员 2 学院",
	"队员 2 学号",
	"队员 2 T 恤尺码",
	"队员 3 姓名",
	"队员 3 学院",
	"队员 3 学号",
	"队员 3 T 恤尺码",
}

func convertToXLSX(teams []exportTeam, schools map[int]string) (err error) {
	f := excelize.NewFile()
	defer func() { err = errors.Join(err, f.Close()) }()
	if err := f.SetDocProps(&excelize.DocProperties{Creator: "UESTC ACM-ICPC Training Team"}); err != nil {
		return fmt.Errorf("set workbook creator: %w", err)
	}
	if err := f.SetSheetRow("Sheet1", "A1", &heading); err != nil {
		return fmt.Errorf("write spreadsheet header: %w", err)
	}
	for i, team := range teams {
		local := "是"
		if team.groupID == observers {
			local = "否"
		}
		row := []string{strconv.Itoa(i + 1), team.TeamName, team.TeamAffiliation, local}
		for _, member := range team.TeamMember {
			row = append(row, member.Name, schools[member.School], member.StuID, member.Tshirt)
		}
		if err := f.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i+2), &row); err != nil {
			return fmt.Errorf("write spreadsheet row %d: %w", i+2, err)
		}
	}
	return f.SaveAs("team_export.xlsx")
}
