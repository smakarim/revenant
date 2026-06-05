package model

import "testing"

func TestRepoRefString(t *testing.T) {
	r := RepoRef{Owner: "acme", Name: "web"}
	if got := r.String(); got != "acme/web" {
		t.Fatalf("got %q, want %q", got, "acme/web")
	}
}

func TestParseRepoRef(t *testing.T) {
	r, err := ParseRepoRef("acme/web")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Owner != "acme" || r.Name != "web" {
		t.Fatalf("got %+v", r)
	}
	if _, err := ParseRepoRef("not-a-repo"); err == nil {
		t.Fatal("expected error for malformed repo ref")
	}
}

func TestOccurrenceHasSource(t *testing.T) {
	o := Occurrence{Source: "history"}
	if o.Source != "history" {
		t.Fatalf("Source = %q", o.Source)
	}
}

func TestGistRef(t *testing.T) {
	g := GistRef{Owner: "bob", ID: "abc123"}
	if g.Owner != "bob" || g.ID != "abc123" {
		t.Fatalf("got %+v", g)
	}
}

func TestCapabilitiesFields(t *testing.T) {
	c := Candidate{Capabilities: "x"}
	f := Finding{Capabilities: "y"}
	if c.Capabilities != "x" || f.Capabilities != "y" {
		t.Fatalf("missing fields: %q %q", c.Capabilities, f.Capabilities)
	}
}
