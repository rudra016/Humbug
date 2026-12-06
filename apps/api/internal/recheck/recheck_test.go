package recheck

import (
	"math"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

func TestMissChance(t *testing.T) {
	for _, c := range []struct {
		hits, before, after int
		want                float64
	}{
		{3, 3, 3, 6.0 / 210},   // the live case: 3 of 3, then 0 of 3
		{3, 3, 2, 1.0 / 15},    // two clean runs aren't enough
		{1, 3, 13, 12.0 / 272}, // seen once in three takes 13
		{1, 3, 12, 12.0 / 240},
		{1, 1, 5, 2.0 / 42},
		{0, 3, 3, 1},       // never seen can't go missing
		{5, 3, 1, 1.0 / 5}, // hits above runs count as all runs
	} {
		if got := MissChance(c.hits, c.before, c.after); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("MissChance(%d, %d, %d) = %v, want %v", c.hits, c.before, c.after, got, c.want)
		}
	}
	if RunsNeeded(3, 3) != 3 || RunsNeeded(1, 3) != 13 || RunsNeeded(1, 1) != 5 {
		t.Errorf("RunsNeeded = %d %d %d", RunsNeeded(3, 3), RunsNeeded(1, 3), RunsNeeded(1, 1))
	}
}

func TestCleanAndNote(t *testing.T) {
	row := func(beforeHits, beforeRuns, afterHits, afterRuns, unfinished int32, other bool) Stats {
		return FromRow(store.RecheckIssueStatsRow{Status: "open", Cause: "prompt", BeforeHits: beforeHits, BeforeRuns: beforeRuns,
			AfterHits: afterHits, AfterRuns: afterRuns, AfterUnfinished: unfinished, OtherEvidence: other})
	}
	for _, c := range []struct {
		name     string
		s        Stats
		change   string
		baseline bool
		clean    bool
		note     string
	}{
		{"fixed", row(3, 3, 0, 3, 0, false), "fixed", true, true, "Seen in 3 of 3 runs before, 0 of 3 now; about a 3% chance that's luck."},
		{"too few runs", row(1, 3, 0, 3, 0, false), "not_confirmed", true, false,
			"Seen in 1 of 3 runs before, 0 of 3 now; about a 29% chance that's luck, too high to call it fixed. About 13 clean runs of these personas would settle it: recheck again with more repeats."},
		{"renamed", row(3, 3, 0, 3, 0, true), "not_confirmed", true, false,
			"Seen in 3 of 3 runs before, 0 of 3 now, but the same personas hit other issues in the recheck, which may be this one under another name, so not confirmed."},
		{"unfinished", row(3, 3, 0, 2, 1, false), "not_confirmed", true, false,
			"Seen in 3 of 3 runs before, 0 of 2 now, but some of the recheck's runs didn't finish, so not confirmed."},
		{"baseline failed", row(3, 3, 0, 3, 0, false), "not_confirmed", false, true,
			"Seen in 3 of 3 runs before, 0 of 3 now; about a 3% chance that's luck, but the baseline persona didn't pass, so not confirmed."},
		{"still there", row(3, 3, 2, 3, 0, false), "still_there", true, false, "Seen in 3 of 3 runs before, 2 of 3 now."},
		{"nothing ran", row(1, 1, 0, 0, 2, false), "not_confirmed", true, false, "The runs that showed it didn't finish, so the recheck can't tell."},
		{"very sure", row(3, 3, 0, 10, 0, false), "fixed", true, true, "Seen in 3 of 3 runs before, 0 of 10 now; under a 1% chance that's luck."},
	} {
		if got := c.s.Clean(); got != c.clean {
			t.Errorf("%s: Clean = %v", c.name, got)
		}
		if got := c.s.Note(c.change, c.baseline); got != c.note {
			t.Errorf("%s: Note =\n  %s\nwant\n  %s", c.name, got, c.note)
		}
		if strings.Contains(c.note, "—") {
			t.Errorf("%s: em dash in note", c.name)
		}
	}
	if Fixable(store.RecheckIssueStatsRow{Status: "open", Cause: "test_artifact"}) || Fixable(store.RecheckIssueStatsRow{Status: "dismissed", Cause: "prompt"}) {
		t.Error("test artifacts and dismissed issues aren't fixable")
	}
}
