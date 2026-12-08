package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

// The fix brief is markdown a coding agent can act on (plan.md section 7a):
// the open issues, each with its likely cause and a few quoted turns, then a
// request to fix the bot and recheck. It never carries full transcripts or
// the bot's headers or command, which can hold secrets.

// briefQuotes is how many quoted turns each issue shows.
const briefQuotes = 3

type briefIssue struct {
	Title    string
	Summary  string
	Severity string
	Cause    string
	Personas []string
	Evidence []briefEvidence
	Total    int // all evidence, shown or not
}

type briefEvidence struct {
	Persona string
	Repeat  *int32
	Turn    *int32
	Quote   string
	Note    string
}

type briefInput struct {
	Project    string
	Bot        string // "Chat completions at https://example.com/v1"
	RoundLabel string // empty for the whole project
	Issues     []briefIssue
	Artifacts  int // open issues left out as test artifacts
}

var causeWords = map[string]string{
	"prompt":  "the bot's instructions (system prompt)",
	"tool":    "a tool or integration the bot calls",
	"data":    "facts or data the bot relies on",
	"unknown": "not clear from the transcripts",
}

var severityWord = map[string]string{"high": "High", "medium": "Medium", "low": "Low"}

func renderBrief(in briefInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Humbug fix brief: %s\n\n", in.Project)
	fmt.Fprintf(&b, "Bot: %s\n", in.Bot)
	scope := "All open issues in the project."
	if in.RoundLabel != "" {
		scope = fmt.Sprintf("Open issues found in %s.", in.RoundLabel)
	}
	fmt.Fprintf(&b, "%s Humbug tested the bot with simulated customers; these are the problems they ran into.\n", scope)

	if len(in.Issues) == 0 {
		b.WriteString("\nNo open issues to fix.\n")
	}
	for i, is := range in.Issues {
		fmt.Fprintf(&b, "\n## %d. %s\n\n", i+1, is.Title)
		fmt.Fprintf(&b, "%s severity. Likely cause: %s.\n", severityWord[is.Severity], causeWords[is.Cause])
		if is.Summary != "" {
			fmt.Fprintf(&b, "%s\n", is.Summary)
		}
		if len(is.Personas) > 0 {
			fmt.Fprintf(&b, "Seen with: %s.\n", strings.Join(is.Personas, ", "))
		}
		if len(is.Evidence) > 0 {
			b.WriteString("\n")
		}
		for _, e := range is.Evidence {
			where := e.Persona
			if e.Repeat != nil {
				where += fmt.Sprintf(", run %d", *e.Repeat)
			}
			if e.Turn != nil {
				where += fmt.Sprintf(", message %d", *e.Turn+1)
			}
			fmt.Fprintf(&b, "- %s: “%s”\n", where, oneLine(e.Quote))
			if e.Note != "" {
				fmt.Fprintf(&b, "  %s\n", e.Note)
			}
		}
		if more := is.Total - len(is.Evidence); more > 0 {
			fmt.Fprintf(&b, "- and %d more in Humbug.\n", more)
		}
	}

	if in.Artifacts == 1 {
		b.WriteString("\nOne more open issue looks like a problem with the test, not the bot, and is left out. Review it in Humbug.\n")
	} else if in.Artifacts > 1 {
		fmt.Fprintf(&b, "\n%d more open issues look like problems with the test, not the bot, and are left out. Review them in Humbug.\n", in.Artifacts)
	}

	if len(in.Issues) > 0 {
		b.WriteString("\n---\n\n")
		b.WriteString("Please fix these in the bot, starting with the highest severity. Change the bot, not the test: don't edit Humbug's personas or their briefs. ")
		b.WriteString("When the bot is running the new version, run a recheck in Humbug so the same personas talk to it again and confirm each fix.\n")
	}
	return b.String()
}

// oneLine keeps a quote on its list line.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// botLine describes the bot without anything that may be secret: the adapter
// and, for HTTP bots, the URL without its query.
func botLine(config []byte) string {
	var cfg struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}
	_ = json.Unmarshal(config, &cfg)
	switch cfg.Type {
	case "command":
		return "a local command"
	case "http", "chat_completions", "websocket":
		label := map[string]string{"http": "HTTP", "chat_completions": "Chat completions", "websocket": "WebSocket"}[cfg.Type]
		u, err := url.Parse(cfg.URL)
		if err != nil || u.Host == "" {
			return label + " endpoint"
		}
		return fmt.Sprintf("%s at %s://%s%s", label, u.Scheme, u.Host, u.Path)
	}
	return "unknown adapter"
}

// GET /projects/{slug}/brief[?round=id]: markdown for a coding agent.
func (s *server) getBrief(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	ctx := r.Context()
	in := briefInput{Project: project.Name, Bot: botLine(project.BotConfig)}

	type row struct {
		issue store.Issue
		count int32
	}
	var rows []row
	var roundID pgtype.UUID
	if rid := r.URL.Query().Get("round"); rid != "" {
		if err := roundID.Scan(rid); err != nil {
			writeError(w, http.StatusNotFound, "round not found")
			return
		}
		round, err := s.q.GetRound(ctx, store.GetRoundParams{ProjectID: project.ID, ID: roundID})
		if err != nil {
			writeError(w, http.StatusNotFound, "round not found")
			return
		}
		in.RoundLabel = round.Round.Label
		list, err := s.q.ListRoundIssues(ctx, store.ListRoundIssuesParams{ProjectID: project.ID, RoundID: roundID})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list the round's issues")
			return
		}
		for _, l := range list {
			if l.Issue.Status == "open" && !l.FixedHere {
				rows = append(rows, row{l.Issue, l.EvidenceCount})
			}
		}
	} else {
		open := "open"
		list, err := s.q.ListIssues(ctx, store.ListIssuesParams{ProjectID: project.ID, Status: &open})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list issues")
			return
		}
		for _, l := range list {
			rows = append(rows, row{l.Issue, l.EvidenceCount})
		}
	}

	for _, rw := range rows {
		if rw.issue.Cause == "test_artifact" {
			in.Artifacts++
			continue
		}
		ev, err := s.q.ListIssueEvidence(ctx, rw.issue.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load the issue's evidence")
			return
		}
		bi := briefIssue{Title: rw.issue.Title, Summary: rw.issue.Summary, Severity: rw.issue.Severity, Cause: rw.issue.Cause}
		seen := map[string]bool{}
		for _, e := range ev {
			if !seen[e.PersonaName] {
				seen[e.PersonaName] = true
				bi.Personas = append(bi.Personas, e.PersonaName)
			}
			// A round's brief quotes that round; the project brief quotes the newest first.
			if roundID.Valid && e.RoundID != roundID {
				continue
			}
			bi.Total++
			if len(bi.Evidence) < briefQuotes && e.Quote != "" {
				bi.Evidence = append(bi.Evidence, briefEvidence{Persona: e.PersonaName, Repeat: e.RepeatIndex, Turn: e.Turn, Quote: e.Quote, Note: e.Note})
			}
		}
		in.Issues = append(in.Issues, bi)
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderBrief(in)))
}
