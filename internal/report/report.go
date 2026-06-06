// Package report renders findings as JSON and as a ranked human table.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/smakarim/revenant/internal/model"
)

// WriteJSON writes findings as indented JSON.
func WriteJSON(w io.Writer, findings []model.Finding) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}

// WriteTable writes a ranked table, omitting findings below minScore.
func WriteTable(w io.Writer, findings []model.Finding, minScore float64) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "SCORE\tTYPE\tSTATUS\tSOURCE\tAUTHORS\tFIRST_COMMIT")
	for _, f := range findings {
		if f.Score < minScore {
			continue
		}
		status := "unverified"
		if f.Verified {
			status = "VERIFIED"
		}
		sha := ""
		if len(f.Occurrences) > 0 {
			sha = f.Occurrences[0].SHA
		}
		fmt.Fprintf(tw, "%.0f\t%s\t%s\t%s\t%d\t%s\n",
			f.Score, f.SecretType, status, sourcesOf(f), f.DistinctAuthors, sha)
	}
	return tw.Flush()
}

// WriteIntel prints a "Key intelligence" section listing findings whose verified
// key was analyzed for capabilities. Emits nothing when none have capabilities.
func WriteIntel(w io.Writer, findings []model.Finding) error {
	any := false
	for _, f := range findings {
		if f.Capabilities != "" {
			any = true
			break
		}
	}
	if !any {
		return nil
	}
	if _, err := fmt.Fprintln(w, "\nKey intelligence:"); err != nil {
		return err
	}
	for _, f := range findings {
		if f.Capabilities == "" {
			continue
		}
		if _, err := fmt.Fprintf(w, "  [%s] %s\n", f.SecretType, f.Capabilities); err != nil {
			return err
		}
	}
	return nil
}

// sourcesOf returns the distinct occurrence sources, sorted and comma-joined
// (e.g. "deleted", "history", or "deleted,history").
func sourcesOf(f model.Finding) string {
	seen := map[string]bool{}
	var s []string
	for _, o := range f.Occurrences {
		if o.Source != "" && !seen[o.Source] {
			seen[o.Source] = true
			s = append(s, o.Source)
		}
	}
	sort.Strings(s)
	return strings.Join(s, ",")
}
