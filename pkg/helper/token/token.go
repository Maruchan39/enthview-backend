package token

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/cockroachdb/errors"
)

const length = 32

func Generate() (string, error) {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.WithStack(err)
	}

	return hex.EncodeToString(buf), nil
}
