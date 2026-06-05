// Package model holds the shared data types passed between pipeline stages.
package model

import (
	"fmt"
	"strings"
	"time"
)

// RepoRef identifies a GitHub repository.
type RepoRef struct {
	Owner string
	Name  string
}

func (r RepoRef) String() string { return r.Owner + "/" + r.Name }

// ParseRepoRef parses "owner/name" into a RepoRef.
func ParseRepoRef(s string) (RepoRef, error) {
	parts := strings.SplitN(strings.TrimSpace(s), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return RepoRef{}, fmt.Errorf("invalid repo ref %q (want owner/name)", s)
	}
	return RepoRef{Owner: parts[0], Name: parts[1]}, nil
}

// GistRef identifies a GitHub gist (owner for correlation, id for the clone URL).
type GistRef struct {
	Owner string
	ID    string
}

// HiddenCommit is a deleted/dangling commit surfaced by a Discoverer.
type HiddenCommit struct {
	Repo         RepoRef
	SHA          string
	Source       string // "clickhouse" | "archive-files" | "bruteforce"
	WasForcePush bool
}

// Candidate is a secret detected in a fetched commit, prior to verification.
type Candidate struct {
	SecretType   string
	Verified     bool
	Capabilities string // safe summary of what a verified key can do; never the raw secret
	Raw          string // the raw secret value (used as the content-addressed dedup key)
	Repo         RepoRef
	SHA          string
	Occurrence   Occurrence
}

// Occurrence records where a secret was seen.
type Occurrence struct {
	Repo         RepoRef
	SHA          string
	AuthorName   string
	AuthorEmail  string
	CommittedAt  time.Time
	WasForcePush bool
	Source       string // "history" | "deleted" | "gist"
}

// Finding is a deduped secret with all its occurrences and a blast-radius score.
type Finding struct {
	SecretType      string
	Verified        bool
	Capabilities    string
	Score           float64
	Occurrences     []Occurrence
	FirstSeen       time.Time
	LastSeen        time.Time
	DistinctAuthors int
}
