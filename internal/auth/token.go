package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

type Token string

func NewToken() Token {
	var buf [32]byte
	rand.Read(buf[:])
	return Token(hex.EncodeToString(buf[:]))
}

func (t Token) Valid(values []string) bool {
	if t == "" || len(values) != 1 {
		return false
	}
	provided := strings.TrimPrefix(values[0], "Bearer ")
	return subtle.ConstantTimeCompare([]byte(provided), []byte(t)) == 1
}
