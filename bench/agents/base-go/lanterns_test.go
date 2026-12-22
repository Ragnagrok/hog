package main

import "testing"

func TestTitle(t *testing.T) {
	if got := title(); got != "Lanterns" {
		t.Errorf("got %q", got)
	}
}
