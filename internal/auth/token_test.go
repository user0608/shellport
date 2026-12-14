package auth

import "testing"

func TestAuthentication(t *testing.T) {
	token := NewToken()
	valid := "Bearer " + string(token)
	if !token.Valid([]string{valid}) || !token.Valid([]string{string(token)}) {
		t.Fatal("rejected valid token")
	}
	wrong := string(NewToken())
	for _, values := range [][]string{
		nil, {""}, {"Bearer "}, {wrong}, {"Bearer " + wrong},
		{valid, valid}, {string(token), valid}, {"Bearer " + valid}, {"Basic " + string(token)},
	} {
		if token.Valid(values) {
			t.Fatal("accepted invalid credentials")
		}
	}
}
