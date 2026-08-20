package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Sign(key, payload string) string {
	m := hmac.New(sha256.New, []byte(key))
	_, _ = m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}
func Verify(key, payload, sig string) bool {
	expected := Sign(key, payload)
	return hmac.Equal([]byte(expected), []byte(sig))
}
