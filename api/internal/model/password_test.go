package model

import "testing"

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		password string
		ok       bool
	}{
		{"short1A", false},
		{"alllowercase1", false},
		{"ALLUPPERCASE1", false},
		{"NoDigitsHere", false},
		{"ValidPass1", true},
		{"  ValidPass1", false},
	}
	for _, c := range cases {
		err := ValidatePassword(c.password)
		if c.ok && err != nil {
			t.Fatalf("expected ok for %q: %v", c.password, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("expected error for %q", c.password)
		}
	}
}
