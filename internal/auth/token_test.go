package auth

import "testing"

func TestAuthentication(t *testing.T) {
	token := NewToken()
	valid := "Bearer " + string(token)
	if !token.Valid([]string{valid}) {
		t.Fatal("rejected valid token")
	}
	for _, values := range [][]string{nil, {"Bearer invalid"}, {string(token)}, {valid, valid}, {"Bearer " + string(NewToken())}} {
		if token.Valid(values) {
			t.Fatal("accepted invalid credentials")
		}
	}
}
