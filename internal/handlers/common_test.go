package handlers

import (
	"strings"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
)

func TestNameRuneBoundaries(t *testing.T) {
	for name, want := range map[string]bool{
		"": false, "熊": true, strings.Repeat("🐼", 25): true, strings.Repeat("队", 26): false,
	} {
		if validateName(&name) != want {
			t.Errorf("unexpected result for %q", name)
		}
	}
}

func TestUserContext(t *testing.T) {
	c := app.NewContext(0)
	if _, err := getUID(c); err != errInvalidCookies {
		t.Error("missing uid should be rejected")
	}
	c.Set("uid", "1")
	if _, err := getUID(c); err != errInvalidCookies {
		t.Error("wrong type should be rejected")
	}
	c.Set("uid", int64(12))
	if id, err := getUID(c); err != nil || id != 12 {
		t.Error("expected uid 12")
	}
}
