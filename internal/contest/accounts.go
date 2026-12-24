package contest

import (
	"fmt"
	"strings"
)

// TeamAccountValidator checks one batch before exporting or sending credentials.
// Its zero value is ready to use. Team names may change during manual review.
type TeamAccountValidator struct {
	owners map[string]int64
}

// Add checks one team's credentials without including them in diagnostics.
func (v *TeamAccountValidator) Add(teamID int64, account, password string) error {
	account = strings.TrimSpace(account)
	if account == "" {
		return fmt.Errorf("missing account for team ID %d", teamID)
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("missing password for team ID %d", teamID)
	}
	if owner, ok := v.owners[account]; ok {
		return fmt.Errorf("duplicate account for team IDs %d and %d", owner, teamID)
	}
	if v.owners == nil {
		v.owners = make(map[string]int64)
	}
	v.owners[account] = teamID
	return nil
}
