// Package recheck decides whether a recheck shows an issue fixed (plan.md
// section 7a, hb-103). Personas run on a model, so an issue can be missed by
// luck: a recheck calls an issue fixed only when that is unlikely and nothing
// else went wrong on the personas that showed it.
package recheck

import (
	"fmt"
	"math"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

// FixedBelow is the largest chance of a lucky miss a fix is accepted at
// (owner, 2026-12-06).
const FixedBelow = 0.05

// MissChance is the chance that an issue seen in hits of before runs shows in
// none of after runs when nothing changed. The issue's rate is unknown, so
// this is the beta-binomial predictive with a uniform prior:
// B(hits+1, before-hits+1+after) / B(hits+1, before-hits+1). Seen in 3 of 3,
// three clean runs give 2.9%; seen in 1 of 3, it takes 13.
func MissChance(hits, before, after int) float64 {
	if hits <= 0 {
		return 1 // never seen in those runs: nothing to confirm
	}
	hits = min(hits, before)
	a, b := float64(hits+1), float64(before-hits+1)
	p := 1.0
	for j := range after {
		p *= (b + float64(j)) / (a + b + float64(j))
	}
	return p
}

// Stats are one issue's runs over the personas that showed it in the source
// round.
type Stats struct {
	BeforeHits int `json:"before_hits"`
	BeforeRuns int `json:"before_runs"`
	AfterHits  int `json:"after_hits"`
	AfterRuns  int `json:"after_runs"`
	// Luck is MissChance when the recheck shows the issue nowhere.
	Luck *float64 `json:"luck,omitempty"`

	unfinished int
	other      bool
}

// FromRow reads the stats of a RecheckIssueStats row.
func FromRow(r store.RecheckIssueStatsRow) Stats {
	s := Stats{
		BeforeHits: int(min(r.BeforeHits, r.BeforeRuns)), BeforeRuns: int(r.BeforeRuns),
		AfterHits: int(r.AfterHits), AfterRuns: int(r.AfterRuns),
		unfinished: int(r.AfterUnfinished), other: r.OtherEvidence,
	}
	if s.AfterHits == 0 && s.BeforeRuns > 0 && s.AfterRuns > 0 {
		l := MissChance(s.BeforeHits, s.BeforeRuns, s.AfterRuns)
		s.Luck = &l
	}
	return s
}

// Clean is the recheck's side of the fixed rule: the issue is gone from
// every finished run of the personas that showed it, those runs all finished,
// those personas have no other evidence (a recurrence under a new name), and
// a lucky miss is under FixedBelow. The baseline is checked by the caller.
func (s Stats) Clean() bool {
	return s.Luck != nil && *s.Luck < FixedBelow && s.unfinished == 0 && !s.other
}

// Fixable is whether an issue of this row may be marked fixed at all.
func Fixable(r store.RecheckIssueStatsRow) bool {
	return r.Status == "open" && r.Cause != "test_artifact"
}

// Note says in words what the counts show, for a change of fixed,
// not_confirmed or still_there; baselinePassed is whether the recheck's
// baseline persona passed.
func (s Stats) Note(change string, baselinePassed bool) string {
	seen := fmt.Sprintf("Seen in %d of %d runs before, %d of %d now", s.BeforeHits, s.BeforeRuns, s.AfterHits, s.AfterRuns)
	switch {
	case change == "still_there" || change == "new" || s.AfterHits > 0:
		return seen + "."
	case s.BeforeRuns == 0 || s.AfterRuns == 0:
		return "The runs that showed it didn't finish, so the recheck can't tell."
	case s.unfinished > 0:
		return seen + ", but some of the recheck's runs didn't finish, so not confirmed."
	case s.other:
		return seen + ", but the same personas hit other issues in the recheck, which may be this one under another name, so not confirmed."
	}
	luck := luckPhrase(*s.Luck)
	switch {
	case change == "fixed":
		return seen + "; " + luck + "."
	case *s.Luck >= FixedBelow:
		return seen + "; " + luck + fmt.Sprintf(", too high to call it fixed. About %d clean runs of these personas would settle it: recheck again with more repeats.", RunsNeeded(s.BeforeHits, s.BeforeRuns))
	case !baselinePassed:
		return seen + "; " + luck + ", but the baseline persona didn't pass, so not confirmed."
	}
	return seen + "; " + luck + ", waiting for triage to confirm."
}

// RunsNeeded is the fewest clean runs that put a lucky miss under FixedBelow
// for an issue seen in hits of before runs (at most 100).
func RunsNeeded(hits, before int) int {
	for m := 1; m <= 100; m++ {
		if MissChance(hits, before, m) < FixedBelow {
			return m
		}
	}
	return 100
}

func luckPhrase(p float64) string {
	if p < 0.01 {
		return "under a 1% chance that's luck"
	}
	return fmt.Sprintf("about a %.0f%% chance that's luck", math.Round(p*100))
}
