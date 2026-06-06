package main

import (
	"context"
	"fmt"
	"os"

	"github.com/smakarim/revenant/internal/correlate"
	"github.com/smakarim/revenant/internal/detect"
	"github.com/smakarim/revenant/internal/discover"
	"github.com/smakarim/revenant/internal/dork"
	"github.com/smakarim/revenant/internal/enumerate"
	"github.com/smakarim/revenant/internal/fetch"
	"github.com/smakarim/revenant/internal/githubclient"
	"github.com/smakarim/revenant/internal/keyintel"
	"github.com/smakarim/revenant/internal/model"
	"github.com/smakarim/revenant/internal/parallel"
	"github.com/smakarim/revenant/internal/report"
	"github.com/smakarim/revenant/internal/scan"
	"github.com/smakarim/revenant/internal/target"
	"github.com/smakarim/revenant/internal/validate"
)

type runConfig struct {
	spec         target.Spec
	tokens       []string
	output       string
	minScore     float64
	reposFile    string
	bruteforce   bool
	noHistory    bool
	noDeleted    bool
	verifiedOnly bool
	members      bool
	noGists      bool
	dork         bool
	domain       string
	dorkFile     string
	dorkMax      int
	analyze      bool
	concurrency  int
}

// scanner is the local alias for the per-repo secret source.
type scanner = scan.RepoScanner

// runPipeline scans every repo (and gist, and dork candidate set) with bounded
// concurrency, optionally enriches, then correlates. Output order is deterministic
// because correlate sorts by score.
func runPipeline(ctx context.Context, repos []model.RepoRef, scanners []scanner, gists []model.GistRef, gistScanner *scan.GistScanner, dorkCands []model.Candidate, enrich func(context.Context, []model.Candidate) []model.Candidate, concurrency int) ([]model.Finding, error) {
	repoCands := parallel.FlatMap(ctx, repos, concurrency, func(ctx context.Context, repo model.RepoRef) []model.Candidate {
		var c []model.Candidate
		for _, sc := range scanners {
			r, err := sc.Scan(ctx, repo)
			if err != nil {
				continue
			}
			c = append(c, r...)
		}
		return c
	})

	var gistCands []model.Candidate
	if gistScanner != nil {
		gistCands = parallel.FlatMap(ctx, gists, concurrency, func(ctx context.Context, g model.GistRef) []model.Candidate {
			c, err := gistScanner.ScanGist(ctx, g)
			if err != nil {
				return nil
			}
			return c
		})
	}

	all := make([]model.Candidate, 0, len(repoCands)+len(gistCands)+len(dorkCands))
	all = append(all, repoCands...)
	all = append(all, gistCands...)
	all = append(all, dorkCands...)
	if enrich != nil {
		all = enrich(ctx, all)
	}
	return correlate.Correlate(ctx, all, correlate.DefaultWeights()), nil
}

// filterVerified keeps only findings confirmed live.
func filterVerified(fs []model.Finding) []model.Finding {
	var out []model.Finding
	for _, f := range fs {
		if f.Verified {
			out = append(out, f)
		}
	}
	return out
}

// firstToken returns the first token or "" (used for clone auth).
func firstToken(tokens []string) string {
	if len(tokens) > 0 {
		return tokens[0]
	}
	return ""
}

// dorkTerm is the search term for dorking: the org or user name.
func dorkTerm(spec target.Spec) string {
	if spec.Org != "" {
		return spec.Org
	}
	return spec.User
}

// dorkEnabled reports whether dorking should run, erroring if enabled without a token.
func dorkEnabled(cfg runConfig) (bool, error) {
	if !cfg.dork {
		return false, nil
	}
	if firstToken(cfg.tokens) == "" {
		return false, fmt.Errorf("dorking requires a token (--tokens): GitHub code search needs authentication")
	}
	if dorkTerm(cfg.spec) == "" {
		return false, fmt.Errorf("dorking requires --org or --user as the search term (--repos has none)")
	}
	return true, nil
}

// dorkCandidates searches GitHub, then fetches + scans each matched file.
func dorkCandidates(ctx context.Context, cfg runConfig, client *githubclient.Client, fsScanner detect.ExecScanner) []model.Candidate {
	det := detect.New(fsScanner)
	verifier := validate.NewTruffleHogVerifier(fsScanner)
	fetcher := fetch.New(client)

	term := dorkTerm(cfg.spec)
	var queries []string
	if cfg.dorkFile != "" {
		b, err := os.ReadFile(cfg.dorkFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "revenant: --dork-file: %v\n", err)
			return nil
		}
		queries = dork.Expand(splitTokensNL(string(b)), term, cfg.domain)
	} else {
		queries = dork.Corpus(term, cfg.domain)
	}

	hits, truncated := dork.Hunt(ctx, &dork.APISearcher{Get: client}, queries, cfg.dorkMax)
	if truncated {
		fmt.Fprintf(os.Stderr, "revenant: dork hits capped at %d (more exist)\n", cfg.dorkMax)
	}

	return parallel.FlatMap(ctx, hits, cfg.concurrency, func(ctx context.Context, h dork.Hit) []model.Candidate {
		content, err := fetcher.FetchFile(ctx, h.Repo, h.Path)
		if err != nil {
			return nil
		}
		occ := model.Occurrence{Repo: h.Repo, SHA: h.Path, Source: "dork"}
		cands, err := det.Detect(ctx, h.Repo, "dorkhit", content, occ)
		if err != nil {
			return nil
		}
		cands, err = validate.Verify(ctx, cands, verifier)
		if err != nil {
			return nil
		}
		return cands
	})
}

// run wires production dependencies and executes the pipeline.
func run(ctx context.Context, cfg runConfig) error {
	client := githubclient.New(githubclient.Config{Tokens: cfg.tokens})
	fsScanner := detect.ExecScanner{}

	useDork, err := dorkEnabled(cfg)
	if err != nil {
		return err
	}

	scanners := buildScanners(cfg, client, fsScanner)
	var gistScanner *scan.GistScanner
	if !cfg.noGists {
		gistScanner = &scan.GistScanner{Git: scan.ExecGitScanner{}, Token: firstToken(cfg.tokens)}
	}
	if len(scanners) == 0 && gistScanner == nil && !useDork {
		return fmt.Errorf("nothing to scan: --no-history, --no-deleted, --no-gists set and --dork off")
	}

	// Only enumerate repos/gists when something will scan them. A dork-only run
	// (no repo scanners, no gists) skips enumeration entirely, so it neither wastes
	// API calls nor fails on an unresolvable target.
	var repos []model.RepoRef
	var gists []model.GistRef
	if len(scanners) > 0 || gistScanner != nil {
		spec, err := specWithFile(cfg)
		if err != nil {
			return err
		}
		repos, gists, err = enumerate.Enumerate(ctx, client, spec, enumerate.Options{Members: cfg.members, Gists: !cfg.noGists})
		if err != nil {
			return err
		}
	}

	var dorkCands []model.Candidate
	if useDork {
		dorkCands = dorkCandidates(ctx, cfg, client, fsScanner)
	}

	var enrich func(context.Context, []model.Candidate) []model.Candidate
	if cfg.analyze {
		analyzers := map[string]keyintel.Analyzer{"Github": &keyintel.GitHubAnalyzer{}}
		enrich = func(ctx context.Context, c []model.Candidate) []model.Candidate {
			return keyintel.Enrich(ctx, c, analyzers)
		}
	}

	findings, err := runPipeline(ctx, repos, scanners, gists, gistScanner, dorkCands, enrich, cfg.concurrency)
	if err != nil {
		return err
	}
	if cfg.verifiedOnly {
		findings = filterVerified(findings)
	}
	if cfg.output != "" {
		f, err := os.Create(cfg.output)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := report.WriteJSON(f, findings); err != nil {
			return err
		}
	}
	if err := report.WriteTable(os.Stdout, findings, cfg.minScore); err != nil {
		return err
	}
	return report.WriteIntel(os.Stdout, findings)
}

// buildScanners assembles the enabled repo scanners from the config. It may return
// an empty slice (e.g. both --no-history and --no-deleted); the caller decides
// whether any source at all is enabled, since gists are a separate source.
func buildScanners(cfg runConfig, client *githubclient.Client, fsScanner detect.ExecScanner) []scanner {
	var scanners []scanner
	if !cfg.noDeleted {
		backends := []discover.Discoverer{
			&discover.ActivityAPI{Get: client},
			&discover.EventsAPI{Get: client},
		}
		if cfg.bruteforce {
			backends = append(backends,
				&discover.Bruteforce{PrefixLen: 4, Probe: discover.NewProbe(client), Limit: 4096})
		}
		scanners = append(scanners, &scan.DeletedScanner{
			Source:   discover.NewRunner(backends...),
			Fetcher:  fetch.New(client),
			Detector: detect.New(fsScanner),
			Verifier: validate.NewTruffleHogVerifier(fsScanner),
		})
	}
	if !cfg.noHistory {
		scanners = append(scanners, &scan.HistoryScanner{Git: scan.ExecGitScanner{}, Token: firstToken(cfg.tokens)})
	}
	return scanners
}

// specWithFile augments the spec with repos loaded from --repos-file.
func specWithFile(cfg runConfig) (target.Spec, error) {
	s := cfg.spec
	if cfg.reposFile != "" {
		b, err := os.ReadFile(cfg.reposFile)
		if err != nil {
			return target.Spec{}, fmt.Errorf("reading --repos-file: %w", err)
		}
		for _, line := range splitTokensNL(string(b)) {
			s.Repos = append(s.Repos, line)
		}
	}
	return s, nil
}

func splitTokensNL(s string) []string {
	var out []string
	for _, line := range split(s, '\n') {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func split(s string, sep rune) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == sep {
			out = append(out, trim(cur))
			cur = ""
			continue
		}
		cur += string(r)
	}
	out = append(out, trim(cur))
	return out
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
