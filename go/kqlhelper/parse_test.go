package kqlhelper

import "testing"

func TestParseSimple(t *testing.T) {
	_, err := ParseQuery("print 1")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
}
