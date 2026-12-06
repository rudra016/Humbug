//go:build goldenexport

package jobs

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// TestExportTriageInput writes the triage input of round
// HUMBUG_EXPORT_ROUND to HUMBUG_EXPORT_OUT, as a starting point for a triage
// golden case (packages/core/triage/testdata/golden). Known issues are left
// out: a case sets its own.
//
//	HUMBUG_EXPORT_ROUND=<uuid> HUMBUG_EXPORT_OUT=/tmp/x.json go test -tags goldenexport -run TestExportTriageInput ./apps/api/internal/jobs/
func TestExportTriageInput(t *testing.T) {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var id pgtype.UUID
	if err := id.Scan(os.Getenv("HUMBUG_EXPORT_ROUND")); err != nil {
		t.Fatal("HUMBUG_EXPORT_ROUND:", err)
	}
	q := store.New(pool)
	round, err := q.GetTriageRound(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	in, _, err := triageInput(ctx, q, id, round)
	if err != nil {
		t.Fatal(err)
	}
	in.Known = nil
	b, _ := json.MarshalIndent(in, "", "  ")
	if err := os.WriteFile(os.Getenv("HUMBUG_EXPORT_OUT"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
