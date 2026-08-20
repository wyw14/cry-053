package crypto

import (
	"cry-053/internal/domain"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func Fingerprint(p domain.ConfigPackage) string {
	b, _ := json.Marshal(p)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
