package toolkit

import "testing"

func TestTools_RandomString(t *testing.T) {
	const numberOfChar = 10
	var tools Tools

	s := tools.RandomString(numberOfChar)
	if len(s) != 10 {
		t.Error("wrong number of char")
	}

}
