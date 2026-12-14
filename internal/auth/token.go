package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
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
	return subtle.ConstantTimeCompare([]byte(values[0]), []byte("Bearer "+t)) == 1
}
