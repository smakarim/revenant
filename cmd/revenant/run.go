package main

import (
	"context"
	"fmt"
	"os"

	"github.com/smakarim/revenant/internal/correlate"
	"github.com/smakarim/revenant/internal/detect"
	"github.com/smakarim/revenant/internal/discover"
	"github.com/smakarim/revenant/internal/fetch"
	"github.com/smakarim/revenant/internal/githubclient"
	"github.com/smakarim/revenant/internal/model"
	"github.com/smakarim/revenant/internal/report"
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
}

// pipelineDeps are the injectable stage functions (faked in tests).
type pipelineDeps struct {
	resolve  func(ctx context.Context) ([]model.RepoRef, error)
	discover func(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error)
	detect   func(ctx context.Context, repo model.RepoRef, c model.HiddenCommit) ([]model.Candidate, error)
}

// runPipeline executes resolve → discover → detect(+validate) → correlate.
func runPipeline(ctx context.Context, d pipelineDeps) ([]model.Finding, error) {
	repos, err := d.resolve(ctx)
	if err != nil {
		return nil, err
	}
	var all []model.Candidate
	for _, repo := range repos {
		commits, err := d.discover(ctx, repo)
		if err != nil {
			continue
		}
		for _, c := range commits {
			cands, err := d.detect(ctx, repo, c)
			if err != nil {
				continue
			}
			all = append(all, cands...)
		}
	}
	return correlate.Correlate(ctx, all, correlate.DefaultWeights()), nil
}

// run wires production dependencies and executes the pipeline.
func run(ctx context.Context, cfg runConfig) error {
	client := githubclient.New(githubclient.Config{Tokens: cfg.tokens})
	scanner := detect.ExecScanner{}
	det := detect.New(scanner)
	fetcher := fetch.New(client)
	verifier := validate.NewTruffleHogVerifier(scanner)

	// ActivityAPI is the precise primary tier (needs a token); EventsAPI is the
	// keyless fallback. Brute-force is a slow last resort, opt-in via --bruteforce.
	backends := []discover.Discoverer{
		&discover.ActivityAPI{Get: client},
		&discover.EventsAPI{Get: client},
	}
	if cfg.bruteforce {
		backends = append(backends,
			&discover.Bruteforce{PrefixLen: 4, Probe: discover.NewProbe(client), Limit: 4096})
	}
	runner := discover.NewRunner(backends...)

	spec, err := specWithFile(cfg)
	if err != nil {
		return err
	}
	deps := pipelineDeps{
		resolve: func(ctx context.Context) ([]model.RepoRef, error) {
			return target.Resolve(ctx, client, spec)
		},
		discover: runner.Run,
		detect: func(ctx context.Context, repo model.RepoRef, hc model.HiddenCommit) ([]model.Candidate, error) {
			res, err := fetcher.Fetch(ctx, repo, hc.SHA)
			if err != nil {
				return nil, err
			}
			res.Occurrence.WasForcePush = hc.WasForcePush
			cands, err := det.Detect(ctx, repo, hc.SHA, res.Patch, res.Occurrence)
			if err != nil {
				return nil, err
			}
			return validate.Verify(ctx, cands, verifier)
		},
	}

	var findings []model.Finding
	findings, err = runPipeline(ctx, deps)
	if err != nil {
		return err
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
	return report.WriteTable(os.Stdout, findings, cfg.minScore)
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
