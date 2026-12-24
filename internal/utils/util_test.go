package utils

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
)

func TestResponseShape(t *testing.T) {
	for want, resp := range map[string]R{
		`{"code":"0","data":[],"msg":"success"}`:   SuccessResp(nil),
		`{"code":"0","data":"ok","msg":"success"}`: SuccessResp("ok"),
		`{"code":"1002","msg":"test"}`:             ErrorResp(berrors.New(berrors.ErrWrongInfo, "test")),
	} {
		got, err := json.Marshal(resp)
		if err != nil || string(got) != want {
			t.Errorf("response %q, err %v", got, err)
		}
	}
}

func TestGeneratedFieldLengths(t *testing.T) {
	for _, n := range []int{0, 1, 8, 32, 64} {
		token, err := GenToken(n)
		if err != nil || len(token) != n || strings.Trim(token, sigma) != "" {
			t.Errorf("unexpected token format for length %d", n)
		}
		b, e := GenSecret(n)
		if e != nil || len(b) != n {
			t.Errorf("unexpected secret length for %d", n)
		}
	}
}

func TestUnicodePassword(t *testing.T) {
	input := strings.Repeat("甲", 64)
	hash, err := HashPassword(&input)
	if err != nil || !ValidatePassword(hash, &input) {
		t.Fatal("64-character password did not round trip")
	}
	other, err := HashPassword(&input)
	if err != nil || *hash == *other {
		t.Fatal("independent password records should have independent salts")
	}
	for _, malformed := range []string{"", "?", "YQ=="} {
		if ValidatePassword(&malformed, &input) {
			t.Fatal("invalid password record accepted")
		}
	}
	different := strings.Repeat("甲", 63) + "乙"
	if ValidatePassword(hash, &different) {
		t.Error("the last character must be checked")
	}
}

func TestPBKDF2Record(t *testing.T) {
	// Python hashlib.pbkdf2_hmac("sha512", ("🐼"*64).encode(), bytes(range(16)), 220000, 32).
	// The stored record is base64(salt || key).
	record := "AAECAwQFBgcICQoLDA0ODyal1sIJqMM3uSBLnlMxW6eNUfy3iwOZCV/phF6ypoa9"
	password := strings.Repeat("🐼", 64)
	if !ValidatePassword(&record, &password) {
		t.Fatal("could not verify independent PBKDF2-HMAC-SHA512 test record")
	}
}
