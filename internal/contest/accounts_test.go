package contest

import (
	"strings"
	"testing"
)

func TestTeamAccountValidator(t *testing.T) {
	const pass = "test-password"
	for _, tc := range []struct{ name, account, password, want string }{
		{"empty account", "", pass, "missing account"},
		{"blank account", " \t　", pass, "missing account"},
		{"empty password", "team002", "", "missing password"},
		{"blank password", "team002", "　 ", "missing password"},
		{"duplicate account", "team001", pass, "duplicate account"},
		{"padded duplicate", " team001 ", pass, "duplicate account"},
		{"distinct accounts", "team002", pass, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var v TeamAccountValidator
			if err := v.Add(15, "team001", pass); err != nil {
				t.Fatal(err)
			}
			err := v.Add(21, tc.account, tc.password)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "21") {
				t.Fatalf("expected %q with team ID 21, got %v", tc.want, err)
			}
			if strings.Contains(err.Error(), pass) {
				t.Error("diagnostic included password")
			}
		})
	}
}
