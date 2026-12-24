package utils

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"math/big"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
)

// GenToken generates a token whose length is `n`.
func GenToken(n int) (string, berrors.Berror) {
	b := make([]byte, n)
	alphabetSize := big.NewInt(int64(len(sigma)))
	for i := range b {
		idx, err := rand.Int(rand.Reader, alphabetSize)
		if err != nil {
			return "", berrors.New(berrors.ErrInternal, err.Error())
		}
		b[i] = sigma[idx.Int64()]
	}
	return string(b), nil
}

// GenSecret returns n cryptographically random bytes.
func GenSecret(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func passwordKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha512.New, password, salt, passwordIterations, passwordKeySize)
}

// HashPassword stores the random salt followed by the derived key.
func HashPassword(pwd string) (string, error) {
	salt := make([]byte, passwordSaltSize)
	rand.Read(salt)
	key, err := passwordKey(pwd, salt)
	if err != nil {
		return "", err
	}
	encoded := base64.StdEncoding.EncodeToString(append(salt, key...))
	return encoded, nil
}

func ValidatePassword(hashedPwd, plainPwd string) bool {
	record, err := base64.StdEncoding.DecodeString(hashedPwd)
	if err != nil || len(record) != passwordSaltSize+passwordKeySize {
		return false
	}
	key, err := passwordKey(plainPwd, record[:passwordSaltSize])
	return err == nil && subtle.ConstantTimeCompare(key, record[passwordSaltSize:]) == 1
}
