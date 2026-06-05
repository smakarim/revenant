// Package report renders findings as JSON and as a ranked human table.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/abdulkarim/revenant/internal/model"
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
	fmt.Fprintln(tw, "SCORE\tTYPE\tSTATUS\tAUTHORS\tFIRST_COMMIT")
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
		fmt.Fprintf(tw, "%.0f\t%s\t%s\t%d\t%s\n",
			f.Score, f.SecretType, status, f.DistinctAuthors, sha)
	}
	return tw.Flush()
}
