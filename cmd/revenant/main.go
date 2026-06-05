package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/abdulkarim/revenant/internal/target"
)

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
		repos                                 []string
		minScore                              float64
	)
	root := &cobra.Command{
		Use:   "revenant",
		Short: "Recover deleted/force-pushed GitHub commits and find live secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			spec, err := buildSpec(org, user, repos, reposFile)
			if err != nil {
				return err
			}
			return run(cmd.Context(), runConfig{
				spec:      spec,
				tokens:    splitTokens(tokens),
				output:    output,
				minScore:  minScore,
				reposFile: reposFile,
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

// --- TEMPORARY stub, replaced in Task 17 ---
type runConfig struct {
	spec      target.Spec
	tokens    []string
	output    string
	minScore  float64
	reposFile string
}

func run(ctx context.Context, cfg runConfig) error { return nil }
