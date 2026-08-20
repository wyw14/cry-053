package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

func Seal(key, value string) string {
	sum := sha256.Sum256([]byte(key + ":" + value))
	return "sealed:" + hex.EncodeToString(sum[:])
}
