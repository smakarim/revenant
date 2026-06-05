package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/smakarim/revenant/internal/model"
)

func sample() []model.Finding {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	return []model.Finding{{
		SecretType:      "AWS",
		Verified:        true,
		Score:           172,
		DistinctAuthors: 2,
		FirstSeen:       time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		LastSeen:        time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
		Occurrences:     []model.Occurrence{{Repo: repo, SHA: "deadbeef", AuthorEmail: "jane@acme.io", Source: "deleted"}},
	}}
}

func TestJSONRoundTrips(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	var back []model.Finding
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(back) != 1 || back[0].SecretType != "AWS" {
		t.Fatalf("round-trip mismatch: %+v", back)
	}
}

func TestTableShowsKeyFields(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, sample(), 0); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"AWS", "VERIFIED", "deleted", "deadbeef", "172", "SOURCE"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table missing %q in:\n%s", want, out)
		}
	}
}

func TestTableMinScoreFilters(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, sample(), 500); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "AWS") {
		t.Fatal("min-score should have filtered the finding out")
	}
}

func TestWriteIntelPrintsWhenPresent(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteIntel(&buf, []model.Finding{{SecretType: "Github", Capabilities: "user:bob; scopes: repo"}}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Key intelligence", "Github", "user:bob"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestWriteIntelEmptyWhenNoCapabilities(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteIntel(&buf, []model.Finding{{SecretType: "AWS"}}); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "" {
		t.Fatalf("expected no output, got %q", buf.String())
	}
}
