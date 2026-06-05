package main

import "testing"

func TestBuildSpecFromFlags(t *testing.T) {
	s, err := buildSpec("acme", "", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Org != "acme" {
		t.Fatalf("got %+v", s)
	}
	if _, err := buildSpec("", "", nil, ""); err == nil {
		t.Fatal("expected error when no target given")
	}
	if _, err := buildSpec("acme", "bob", nil, ""); err == nil {
		t.Fatal("expected error when multiple targets given")
	}
}
