package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/smakarim/revenant/internal/target"
)

const banner = `
 ____                                 _
|  _ \ _____   _____ _ __   __ _ _ __ | |_
| |_) / _ \ \ / / _ \ '_ \ / _' | '_ \| __|
|  _ <  __/\ V /  __/ | | | (_| | | | | |_
|_| \_\___| \_/ \___|_| |_|\__,_|_| |_|\__|

  Recover deleted GitHub commits and scan them for live secrets
  by smakarim
`

func buildSpec(org, user string, repos []string, reposFile string) (target.Spec, error) {
	set := 0
	if org != "" {
		set++
	}
	if user != "" {
		set++
	}
	if len(repos) > 0 || reposFile != "" {
		set++
	}
	if set == 0 {
		return target.Spec{}, fmt.Errorf("specify exactly one of --org, --user, --repos/--repos-file")
	}
	if set > 1 {
		return target.Spec{}, fmt.Errorf("specify only one target type")
	}
	return target.Spec{Org: org, User: user, Repos: repos}, nil
}

func main() {
	var (
		org, user, reposFile, output, tokens string
		repos                                []string
		minScore                             float64
		bruteforce                           bool
		noHistory, noDeleted, verifiedOnly   bool
		members, noGists                     bool
		dork                                 bool
		analyze                              bool
		domain, dorkFile                     string
		dorkMax                              int
		concurrency                          int
	)
	root := &cobra.Command{
		Use:   "revenant",
		Short: "Recover deleted/force-pushed GitHub commits and find live secrets",
		Long: `Revenant recovers deleted and force-pushed GitHub commits and scans them for live
secrets. In one run it also scans reachable history, public gists, and, with --dork,
all of GitHub via code search. Findings are verified with TruffleHog, attributed to the
author who committed them, and ranked by blast radius.

Requires TruffleHog on your PATH. A token (--tokens) is recommended for the activity log
and required for --dork. See https://github.com/smakarim/revenant for details.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprint(os.Stderr, banner)
			spec, err := buildSpec(org, user, repos, reposFile)
			if err != nil {
				return err
			}
			return run(cmd.Context(), runConfig{
				spec:         spec,
				tokens:       splitTokens(tokens),
				output:       output,
				minScore:     minScore,
				reposFile:    reposFile,
				bruteforce:   bruteforce,
				noHistory:    noHistory,
				noDeleted:    noDeleted,
				verifiedOnly: verifiedOnly,
				members:      members,
				noGists:      noGists,
				dork:         dork,
				domain:       domain,
				dorkFile:     dorkFile,
				dorkMax:      dorkMax,
				analyze:      analyze,
				concurrency:  concurrency,
			})
		},
	}
	root.Flags().StringVar(&org, "org", "", "target organization")
	root.Flags().StringVar(&user, "user", "", "target user")
	root.Flags().StringSliceVar(&repos, "repos", nil, "explicit owner/name repos (comma-separated)")
	root.Flags().StringVar(&reposFile, "repos-file", "", "file with newline-delimited owner/name repos")
	root.Flags().StringVarP(&output, "output", "o", "", "write JSON findings to this file")
	root.Flags().StringVar(&tokens, "tokens", "", "optional GitHub PATs (comma-separated) for speed")
	root.Flags().Float64Var(&minScore, "min-score", 0, "hide findings below this blast-radius score")
	root.Flags().BoolVar(&bruteforce, "bruteforce", false, "also brute-force short SHAs (slow keyless fallback; off by default)")
	root.Flags().BoolVar(&noHistory, "no-history", false, "skip scanning each repo's reachable history")
	root.Flags().BoolVar(&noDeleted, "no-deleted", false, "skip mining deleted/force-pushed commits")
	root.Flags().BoolVar(&verifiedOnly, "verified-only", false, "report only secrets confirmed live")
	root.Flags().BoolVar(&members, "members", false, "also enumerate org members and scan their personal repos + gists")
	root.Flags().BoolVar(&noGists, "no-gists", false, "skip scanning gists (on by default)")
	root.Flags().BoolVar(&dork, "dork", false, "search all of GitHub for the target's leaks (requires --tokens)")
	root.Flags().StringVar(&domain, "domain", "", "extra dork search term, e.g. a company domain")
	root.Flags().StringVar(&dorkFile, "dork-file", "", "custom dork templates ({term}/{domain}); overrides built-in corpus")
	root.Flags().IntVar(&dorkMax, "dork-max", 200, "cap on total dork hits scanned")
	root.Flags().BoolVar(&analyze, "analyze", false, "enumerate capabilities of verified keys (GitHub tokens)")
	root.Flags().IntVar(&concurrency, "concurrency", 8, "max repos/gists/dork-hits scanned in parallel")
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func splitTokens(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}
