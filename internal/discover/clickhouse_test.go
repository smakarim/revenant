package discover

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestClickHouseParsesRows(t *testing.T) {
	ch := &ClickHouse{Query: func(_ context.Context, _ string) ([]CHRow, error) {
		return []CHRow{{SHA: "abc123", ForcePush: true}, {SHA: "", ForcePush: true}}, nil
	}}
	got, err := ch.Discover(context.Background(), model.RepoRef{Owner: "acme", Name: "web"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SHA != "abc123" || got[0].Source != "clickhouse" {
		t.Fatalf("got %+v", got)
	}
}
