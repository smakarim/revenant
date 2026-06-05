package scan

import (
	"context"

	"github.com/smakarim/revenant/internal/model"
)

// GistScanner scans a gist's history via TruffleHog. A gist is a git repo, so this
// reuses the same git-scan path as HistoryScanner; findings are tagged Source="gist".
type GistScanner struct {
	Git   gitScanner
	Token string // clone auth; "" = keyless
}

// gistCloneURL builds the gist clone URL, embedding the token (x-access-token form)
// when present.
func gistCloneURL(id, token string) string {
	if token != "" {
		return "https://x-access-token:" + token + "@gist.github.com/" + id + ".git"
	}
	return "https://gist.github.com/" + id + ".git"
}

// ScanGist runs TruffleHog over the gist and returns candidates. The gist is modeled
// as RepoRef{Owner, "gist/<id>"} so findings flow through the existing report.
func (s *GistScanner) ScanGist(ctx context.Context, gist model.GistRef) ([]model.Candidate, error) {
	lines, err := s.Git.ScanGit(ctx, gistCloneURL(gist.ID, s.Token))
	if err != nil {
		return nil, err
	}
	repo := model.RepoRef{Owner: gist.Owner, Name: "gist/" + gist.ID}
	return candidatesFromGitLines(lines, repo, "gist"), nil
}
