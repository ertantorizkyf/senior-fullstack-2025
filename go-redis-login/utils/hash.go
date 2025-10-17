package utils

import (
	"crypto/sha1"
	"encoding/hex"
)

func HashPassword(password string) string {
	h := sha1.New()
	h.Write([]byte(password))

	return hex.EncodeToString(h.Sum(nil))
}

func ComparePasswords(password string, hashedPassword string) bool {
	return HashPassword(password) == hashedPassword
}
