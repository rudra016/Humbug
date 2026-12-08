package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/models"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/converse"
)

// Which models a round may use, and their defaults, come from the model
// scheme (internal/models, s.cfg.Models), per the workspace's plan.

const (
	defaultRoundTurns = 16
	maxRoundLabel     = 80
)

type callerJSON struct {
	Family string `json:"family"`
	Model  string `json:"model"`
}

type roundCounts struct {
	Queued    int32 `json:"queued"`
	Running   int32 `json:"running"`
	Done      int32 `json:"done"`
	Failed    int32 `json:"failed"`
	Cancelled int32 `json:"cancelled"`
}

type roundJSON struct {
	ID         string      `json:"id"`
	Label      string      `json:"label"`
	Status     string      `json:"status"`
	Repeats    int32       `json:"repeats"`
	MaxTurns   int32       `json:"max_turns"`
	Caller     callerJSON  `json:"caller"`
	Validator  *callerJSON `json:"validator"`
	Counts     roundCounts `json:"counts"`
	Total      int32       `json:"total"`
	CreatedAt  time.Time   `json:"created_at"`
	StartedAt  *time.Time  `json:"started_at"`
	FinishedAt *time.Time  `json:"finished_at"`
	// A recheck's source round, and the persona it reruns as the baseline.
	RecheckOf         *string `json:"recheck_of"`
	RecheckOfLabel    *string `json:"recheck_of_label"`
	BaselinePersonaID *string `json:"baseline_persona_id"`
}

type runPersonaJSON struct {
	ID        string `json:"id"`
	Archetype string `json:"archetype"`
	Name      string `json:"name"`
	Face      int    `json:"face"`
}

type runSummaryJSON struct {
	ID           string         `json:"id"`
	Persona      runPersonaJSON `json:"persona"`
	RepeatIndex  int32          `json:"repeat_index"`
	Status       string         `json:"status"`
	Turns        int32          `json:"turns"`
	InputTokens  int32          `json:"input_tokens"`
	OutputTokens int32          `json:"output_tokens"`
	Error        *string        `json:"error"`
	StartedAt    *time.Time     `json:"started_at"`
	FinishedAt   *time.Time     `json:"finished_at"`
}

type runJSON struct {
	ID           string          `json:"id"`
	Persona      runPersonaJSON  `json:"persona"`
	RepeatIndex  int32           `json:"repeat_index"`
	Status       string          `json:"status"`
	Transcript   json.RawMessage `json:"transcript"`
	InputTokens  int32           `json:"input_tokens"`
	OutputTokens int32           `json:"output_tokens"`
	CostMicrousd int64           `json:"cost_microusd"`
	Error        *string         `json:"error"`
	StartedAt    *time.Time      `json:"started_at"`
	FinishedAt   *time.Time      `json:"finished_at"`
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func faceOf(spec []byte) int {
	var fs faceSpec
	_ = json.Unmarshal(spec, &fs)
	return fs.Face
}

func toRoundJSON(r store.Round, c roundCounts, total int32) roundJSON {
	var caller, validator callerJSON
	_ = json.Unmarshal(r.Caller, &caller)
	_ = json.Unmarshal(r.Validator, &validator)
	var v *callerJSON
	if validator.Family != "" {
		v = &validator
	}
	return roundJSON{
		ID: r.ID.String(), Label: r.Label, Status: r.Status, Repeats: r.Repeats, MaxTurns: r.MaxTurns,
		Caller: caller, Validator: v, Counts: c, Total: total, CreatedAt: r.CreatedAt.Time,
		StartedAt: timePtr(r.StartedAt), FinishedAt: timePtr(r.FinishedAt),
	}
}

func roundFromList(row store.ListRoundsRow) roundJSON {
	out := toRoundJSON(row.Round, roundCounts{row.Queued, row.Running, row.Done, row.Failed, row.Cancelled}, row.Total)
	return withRecheck(out, row.Round, row.RecheckOfLabel, row.BaselinePersonaID)
}

func roundFromGet(row store.GetRoundRow) roundJSON {
	out := toRoundJSON(row.Round, roundCounts{row.Queued, row.Running, row.Done, row.Failed, row.Cancelled}, row.Total)
	return withRecheck(out, row.Round, row.RecheckOfLabel, row.BaselinePersonaID)
}

func withRecheck(out roundJSON, r store.Round, label string, baseline pgtype.UUID) roundJSON {
	out.RecheckOf, out.BaselinePersonaID = uuidString(r.RecheckOf), uuidString(baseline)
	if out.RecheckOf != nil && label != "" {
		out.RecheckOfLabel = &label
	}
	return out
}

func summaryFromRun(row store.GetRunInProjectRow) runSummaryJSON {
	var turns []converse.Turn
	_ = json.Unmarshal(row.Run.Transcript, &turns)
	r := row.Run
	return runSummaryJSON{
		ID: r.ID.String(), RepeatIndex: r.RepeatIndex, Status: r.Status, Turns: int32(len(turns)),
		Persona:     runPersonaJSON{ID: r.PersonaID.String(), Archetype: row.Archetype, Name: row.PersonaName, Face: faceOf(row.FaceSpec)},
		InputTokens: r.InputTokens, OutputTokens: r.OutputTokens, Error: r.Error,
		StartedAt: timePtr(r.StartedAt), FinishedAt: timePtr(r.FinishedAt),
	}
}

type createRoundRequest struct {
	Label     string      `json:"label"`
	Repeats   *int32      `json:"repeats"`
	MaxTurns  *int32      `json:"max_turns"`
	Caller    callerJSON  `json:"caller"`
	Validator *callerJSON `json:"validator"`
	// PersonaIDs limits the round to these personas; empty means every
	// enabled persona (or, for a recheck, the personas with open issues).
	PersonaIDs []string `json:"persona_ids"`
	// RecheckOf makes the round a recheck of a done round (plan.md 7a).
	RecheckOf string `json:"recheck_of"`
}

// roundPlan is a validated round, ready to create.
type roundPlan struct {
	label             string
	repeats, maxTurns int32
	caller, validator callerJSON
	personas          []pgtype.UUID // nil: every enabled persona
	recheckOf         pgtype.UUID   // with personas and baseline from that round
	baseline          pgtype.UUID
}

func (s *server) createRound(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var req createRoundRequest
	if !decodeBody(w, r, &req, 8<<10) {
		return
	}
	s.startRound(w, r, project, p, req)
}

// recheckRound is POST /rounds/{id}/recheck: createRound with recheck_of.
// API tokens may call it, under the project's agent cap.
func (s *server) recheckRound(w http.ResponseWriter, r *http.Request) {
	caller, _ := auth.FromContext(r.Context())
	project, p, ok := s.loadProject(w, r, !caller.IsToken())
	if !ok {
		return
	}
	var req createRoundRequest
	if r.ContentLength != 0 && !decodeBody(w, r, &req, 8<<10) {
		return
	}
	req.RecheckOf = chi.URLParam(r, "id")
	s.startRound(w, r, project, p, req)
}

func (s *server) startRound(w http.ResponseWriter, r *http.Request, project store.Project, p auth.Principal, req createRoundRequest) {
	var plan roundPlan
	var fields map[string]string
	var status int
	if strings.TrimSpace(req.RecheckOf) != "" {
		plan, fields, status = s.planRecheck(r, project, p, req)
	} else {
		plan, fields, status = s.planRound(r, project, p, req)
	}
	if status == http.StatusNotFound {
		writeError(w, status, "round not found")
		return
	}
	if status == http.StatusConflict {
		writeError(w, status, fields["recheck_of"])
		return
	}
	if status != 0 {
		writeError(w, status, "could not plan the round")
		return
	}
	missing, mErr := s.missingSecretsProblem(r.Context(), project)
	if mErr != nil {
		writeError(w, http.StatusInternalServerError, "could not plan the round")
		return
	}
	if missing != "" {
		if fields == nil {
			fields = map[string]string{}
		}
		fields["bot_config"] = missing
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": fields})
		return
	}
	var tokenID pgtype.UUID
	if p.IsToken() {
		_ = tokenID.Scan(p.TokenID)
	}
	var createdBy *string
	if p.UserID != "" {
		createdBy = &p.UserID
	}

	errNoPersonas := errors.New("no enabled personas")
	errUnknownPersonas := errors.New("unknown personas")
	var out roundJSON
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		if plan.label == "" {
			n, err := q.CountRounds(r.Context(), project.ID)
			if err != nil {
				return err
			}
			plan.label = fmt.Sprintf("Round %d", n+1)
		}
		var estimate int64
		if tokenID.Valid {
			var err error
			if estimate, err = s.checkAgentCap(r.Context(), q, project.ID, plan); err != nil {
				return err
			}
		}
		callerRaw, _ := json.Marshal(plan.caller)
		validatorRaw := []byte("{}")
		if plan.validator.Family != "" {
			validatorRaw, _ = json.Marshal(plan.validator)
		}
		round, err := q.CreateRound(r.Context(), store.CreateRoundParams{
			ProjectID: project.ID, Label: plan.label, Repeats: plan.repeats, MaxTurns: plan.maxTurns,
			Caller: callerRaw, Validator: validatorRaw, CreatedBy: createdBy, RecheckOf: plan.recheckOf,
		})
		if err != nil {
			return err
		}
		if tokenID.Valid {
			if err := q.SetRoundStartedByToken(r.Context(), store.SetRoundStartedByTokenParams{ID: round.ID, StartedByToken: tokenID, AgentEstimateMicrousd: &estimate}); err != nil {
				return err
			}
		}
		var pinned []pgtype.UUID
		switch {
		case plan.recheckOf.Valid:
			ids := plan.personas
			if plan.baseline.Valid {
				ids = append(slices.Clone(ids), plan.baseline)
			}
			pinned, err = q.PinRecheckPersonas(r.Context(), store.PinRecheckPersonasParams{
				RoundID: round.ID, SourceRoundID: plan.recheckOf, PersonaIds: ids, Baseline: plan.baseline,
			})
			if err == nil && len(pinned) != len(ids) {
				err = errUnknownPersonas
			}
		case plan.personas != nil:
			pinned, err = q.PinChosenPersonas(r.Context(), store.PinChosenPersonasParams{RoundID: round.ID, ProjectID: project.ID, PersonaIds: plan.personas})
			if err == nil && len(pinned) != len(plan.personas) {
				err = errUnknownPersonas
			}
		default:
			pinned, err = q.PinRoundPersonas(r.Context(), store.PinRoundPersonasParams{RoundID: round.ID, ProjectID: project.ID})
		}
		if err != nil {
			return err
		}
		if len(pinned) == 0 {
			return errNoPersonas
		}
		runIDs, err := q.CreateRuns(r.Context(), store.CreateRunsParams{RoundID: round.ID, Repeats: plan.repeats})
		if err != nil {
			return err
		}
		if err := s.enqueueRuns(r, tx, runIDs); err != nil {
			return err
		}
		row, err := q.GetRound(r.Context(), store.GetRoundParams{ProjectID: project.ID, ID: round.ID})
		out = roundFromGet(row)
		return err
	})
	var overCap *agentCapError
	switch {
	case errors.As(err, &overCap):
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": overCap.Error(), "cap": overCap.spend})
	case errors.Is(err, errNoPersonas):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": map[string]string{"personas": "enable at least one persona"}})
	case errors.Is(err, errUnknownPersonas):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": map[string]string{"persona_ids": "includes a persona that isn't in this project, is turned off, or wasn't in the round being rechecked"}})
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not create round")
	default:
		writeJSON(w, http.StatusCreated, out)
	}
}

// planRound checks a new round's settings and picks its models.
func (s *server) planRound(r *http.Request, project store.Project, p auth.Principal, req createRoundRequest) (roundPlan, map[string]string, int) {
	plan := roundPlan{label: strings.TrimSpace(req.Label), repeats: 3, maxTurns: botMaxTurns(project.BotConfig)}
	fields := map[string]string{}
	if utf8.RuneCountInString(plan.label) > maxRoundLabel {
		fields["label"] = fmt.Sprintf("at most %d characters", maxRoundLabel)
	}
	if req.Repeats != nil {
		plan.repeats = *req.Repeats
	}
	if plan.repeats < 1 || plan.repeats > 10 {
		fields["repeats"] = "between 1 and 10"
	}
	if req.MaxTurns != nil {
		plan.maxTurns = *req.MaxTurns
	}
	if plan.maxTurns < 2 || plan.maxTurns > 40 {
		fields["max_turns"] = "between 2 and 40"
	}
	if req.PersonaIDs != nil {
		ids, ok := parseUUIDs(req.PersonaIDs)
		switch {
		case !ok:
			fields["persona_ids"] = "persona ids must be uuids"
		case len(ids) == 0:
			fields["persona_ids"] = "choose at least one persona, or leave it out for all of them"
		}
		plan.personas = ids
	}
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		return plan, nil, http.StatusInternalServerError
	}
	caller, problem := s.pickCaller(sources, allowance, req.Caller)
	if problem != "" {
		fields["caller"] = problem
	} else if plan.validator, problem = s.pickValidator(sources, allowance, caller, req.Validator); problem != "" {
		fields["validator"] = problem
	}
	plan.caller = caller
	return plan, fields, 0
}

// planRecheck copies a done round's frozen settings and picks its personas:
// the chosen ones, else those with open issues in that round, plus one
// baseline persona that passed there (pickBaseline).
func (s *server) planRecheck(r *http.Request, project store.Project, p auth.Principal, req createRoundRequest) (roundPlan, map[string]string, int) {
	var plan roundPlan
	fields := map[string]string{}
	if err := plan.recheckOf.Scan(strings.TrimSpace(req.RecheckOf)); err != nil {
		return plan, nil, http.StatusNotFound
	}
	src, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: project.ID, ID: plan.recheckOf})
	if errors.Is(err, pgx.ErrNoRows) {
		return plan, nil, http.StatusNotFound
	}
	if err != nil {
		return plan, nil, http.StatusInternalServerError
	}
	if src.Round.Status != "done" {
		return plan, map[string]string{"recheck_of": "only a done round can be rechecked"}, http.StatusConflict
	}
	plan.label = strings.TrimSpace(req.Label)
	if plan.label == "" {
		plan.label = clipRunes("Recheck of "+src.Round.Label, maxRoundLabel)
	}
	if utf8.RuneCountInString(plan.label) > maxRoundLabel {
		fields["label"] = fmt.Sprintf("at most %d characters", maxRoundLabel)
	}
	plan.repeats, plan.maxTurns = src.Round.Repeats, src.Round.MaxTurns
	// More repeats make a fix easier to confirm (hb-103).
	if req.Repeats != nil {
		plan.repeats = *req.Repeats
		if plan.repeats < 1 || plan.repeats > 10 {
			fields["repeats"] = "between 1 and 10"
		}
	}
	var srcCaller, srcValidator callerJSON
	_ = json.Unmarshal(src.Round.Caller, &srcCaller)
	_ = json.Unmarshal(src.Round.Validator, &srcValidator)

	// The same models, if the plan and keys still allow them.
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		return plan, nil, http.StatusInternalServerError
	}
	caller, problem := s.pickCaller(sources, allowance, srcCaller)
	if problem != "" {
		fields["caller"] = problem
	} else if srcValidator.Family != "" {
		if plan.validator, problem = s.pickValidator(sources, allowance, caller, &srcValidator); problem != "" {
			fields["validator"] = problem
		}
	}
	plan.caller = caller

	if req.PersonaIDs != nil {
		ids, ok := parseUUIDs(req.PersonaIDs)
		if !ok || len(ids) == 0 {
			fields["persona_ids"] = "choose at least one persona of the round, as uuids"
		}
		plan.personas = ids
	} else {
		plan.personas, err = s.q.ListRecheckAffected(r.Context(), plan.recheckOf)
		if err != nil {
			return plan, nil, http.StatusInternalServerError
		}
		if len(plan.personas) == 0 {
			fields["persona_ids"] = "this round has no open issues to recheck; choose the personas to run"
		}
	}
	if len(fields) > 0 {
		return plan, fields, 0
	}
	reports, _, err := s.roundReport(r, plan.recheckOf.String())
	if err != nil {
		return plan, nil, http.StatusInternalServerError
	}
	plan.baseline = pickBaseline(reports, plan.personas)
	return plan, fields, 0
}

// pickBaseline is the persona a recheck reruns to show nothing else broke:
// one not being rechecked whose every run passed and whose actions stayed
// the same, with the fewest findings, a cooperative persona first on a tie.
// None when no persona qualifies.
func pickBaseline(reports []personaReportJSON, rechecked []pgtype.UUID) pgtype.UUID {
	skip := map[string]bool{}
	for _, id := range rechecked {
		skip[id.String()] = true
	}
	var best *personaReportJSON
	for i := range reports {
		rp := &reports[i]
		if skip[rp.Persona.ID] || !passedAll(rp) {
			continue
		}
		if best == nil || len(rp.Issues) < len(best.Issues) ||
			(len(rp.Issues) == len(best.Issues) && rp.Persona.Archetype == "cooperative" && best.Persona.Archetype != "cooperative") {
			best = rp
		}
	}
	var id pgtype.UUID
	if best != nil {
		_ = id.Scan(best.Persona.ID)
	}
	return id
}

func passedAll(rp *personaReportJSON) bool {
	if len(rp.RunResults) == 0 || (rp.SameActions != nil && *rp.SameActions == "DIFFERENT") {
		return false
	}
	for _, rr := range rp.RunResults {
		if rr.Result == nil || *rr.Result != "pass" {
			return false
		}
	}
	return true
}

func parseUUIDs(in []string) ([]pgtype.UUID, bool) {
	out := make([]pgtype.UUID, 0, len(in))
	seen := map[string]bool{}
	for _, s := range in {
		var id pgtype.UUID
		if id.Scan(strings.TrimSpace(s)) != nil {
			return nil, false
		}
		if !seen[id.String()] {
			seen[id.String()] = true
			out = append(out, id)
		}
	}
	return out, true
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// pickCaller resolves the round's caller from the model scheme: the family
// and model asked for when the plan offers them (the family's best model when
// model is empty), else the plan's first caller with a usable key (the
// workspace's own or the platform's). problem is the fields.caller message.
func (s *server) pickCaller(sources map[string]keys.Source, allowance keys.Allowance, req callerJSON) (callerJSON, string) {
	scheme := s.cfg.Models
	family, model := strings.TrimSpace(req.Family), strings.TrimSpace(req.Model)
	if family == "" {
		if m, ok := scheme.Pick(allowance.Plan, models.Caller, hasKey(sources), nil); ok {
			return asCaller(m), ""
		}
		return callerJSON{}, noKeyProblem(s, allowance, models.Caller)
	}
	m, problem := scheme.Find(allowance.Plan, models.Caller, family, model)
	switch {
	case problem != "":
		return asCaller(m), problem
	case sources[m.Family] == "":
		return asCaller(m), keys.Problem(s.cfg, m.Family, allowance)
	}
	return asCaller(m), ""
}

// pickValidator resolves the round's validator the same way, keeping the
// scheme's separation from the caller (models.Scheme.Apart). problem is the
// fields.validator message.
func (s *server) pickValidator(sources map[string]keys.Source, allowance keys.Allowance, caller callerJSON, req *callerJSON) (callerJSON, string) {
	scheme := s.cfg.Models
	from := models.Model{Family: caller.Family, Model: caller.Model}
	apart := func(m models.Model) bool { return scheme.Apart(from, m) == nil }
	if req != nil && strings.TrimSpace(req.Family) != "" {
		family, model := strings.TrimSpace(req.Family), strings.TrimSpace(req.Model)
		m, problem := scheme.Find(allowance.Plan, models.Validator, family, model)
		if model == "" {
			// The family's best validator that's apart from the caller.
			for _, o := range scheme.Offered(allowance.Plan, models.Validator) {
				if o.Family == family && apart(o) {
					m = o
					break
				}
			}
		}
		switch {
		case problem != "":
			return asCaller(m), problem
		case !apart(m):
			return asCaller(m), separationProblem(scheme.Apart(from, m))
		case sources[m.Family] == "":
			return asCaller(m), keys.Problem(s.cfg, m.Family, allowance)
		}
		return asCaller(m), ""
	}
	if m, ok := scheme.Pick(allowance.Plan, models.Validator, hasKey(sources), apart); ok {
		return asCaller(m), ""
	}
	if m, ok := scheme.Pick(allowance.Plan, models.Validator, hasKey(sources), nil); ok {
		return callerJSON{}, separationProblem(scheme.Apart(from, m))
	}
	return callerJSON{}, noKeyProblem(s, allowance, models.Validator)
}

func hasKey(sources map[string]keys.Source) func(string) bool {
	return func(f string) bool { return sources[f] != "" }
}

func asCaller(m models.Model) callerJSON { return callerJSON{Family: m.Family, Model: m.Model} }

// noKeyProblem explains why none of the plan's models for role can run.
// Without platform keys it names every provider that would do; with them,
// it is the key (or allowance) problem of the best one.
func noKeyProblem(s *server, allowance keys.Allowance, r models.Role) string {
	offered := s.cfg.Models.Offered(allowance.Plan, r)
	if len(offered) == 0 {
		return fmt.Sprintf("the %s plan offers no %s models", s.cfg.Models.PlanName(allowance.Plan), r)
	}
	if len(s.cfg.PlatformKeys) > 0 {
		return keys.Problem(s.cfg, offered[0].Family, allowance)
	}
	var names []string
	for _, m := range offered {
		if n := providerNames[m.Family]; n != "" && !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	msg := "this workspace has no model provider key: add " + orList(names) + " key in settings"
	if slices.ContainsFunc(offered, func(m models.Model) bool { return m.Family == "groq" }) {
		msg += " (a free Groq key is enough to try Humbug)"
	}
	return msg
}

// orList is "an A, B or C".
func orList(names []string) string {
	if len(names) == 0 {
		return "a"
	}
	out := names[0]
	if len(names) > 1 {
		out = strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
	}
	if strings.ContainsRune("AEIOU", rune(out[0])) {
		return "an " + out
	}
	return "a " + out
}

func separationProblem(err error) string {
	msg := err.Error()
	return strings.ToUpper(msg[:1]) + msg[1:] + ". Choose another validator model."
}

// enqueueRuns adds one converse job per run inside tx, so jobs exist only if
// the runs do.
func (s *server) enqueueRuns(r *http.Request, tx pgx.Tx, runIDs []pgtype.UUID) error {
	params := make([]river.InsertManyParams, 0, len(runIDs))
	for _, id := range runIDs {
		args := jobs.ConverseArgs{RunID: id.String()}
		opts := args.InsertOpts()
		if s.jobQueue != "" {
			opts.Queue = s.jobQueue
		}
		params = append(params, river.InsertManyParams{Args: args, InsertOpts: &opts})
	}
	_, err := s.jobs.InsertManyTx(r.Context(), tx, params)
	return err
}

// botMaxTurns reads max_turns from a bot config without resolving secrets.
func botMaxTurns(cfg []byte) int32 {
	var c struct {
		MaxTurns int32 `json:"max_turns"`
	}
	if json.Unmarshal(cfg, &c) == nil && c.MaxTurns >= 2 && c.MaxTurns <= 40 {
		return c.MaxTurns
	}
	return defaultRoundTurns
}

func (s *server) listRounds(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	rows, err := s.q.ListRounds(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list rounds")
		return
	}
	out := make([]roundJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, roundFromList(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"rounds": out})
}

func (s *server) getRound(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	runs, err := s.runSummaries(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load runs")
		return
	}
	share, err := s.roundShare(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the round's link")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		roundJSON
		Runs  []runSummaryJSON `json:"runs"`
		Share *shareJSON       `json:"share"`
	}{round, runs, share})
}

func (s *server) cancelRound(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	var id pgtype.UUID
	_ = id.Scan(round.ID)
	err := s.inTx(r.Context(), func(q *store.Queries) error {
		if err := q.CancelRoundRuns(r.Context(), id); err != nil {
			return err
		}
		return q.CancelRound(r.Context(), id)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel round")
		return
	}
	if round, ok = s.roundOr404(w, r, project.ID); ok {
		writeJSON(w, http.StatusOK, round)
	}
}

func (s *server) getRun(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	row, ok := s.runOr404(w, r, project.ID)
	if !ok {
		return
	}
	run := row.Run
	sum := summaryFromRun(row)
	rows, err := s.q.ListRunScores(r.Context(), store.ListRunScoresParams{RunID: run.ID, RoundID: run.RoundID, PersonaID: run.PersonaID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load scores")
		return
	}
	scores := make([]scoreJSON, 0, len(rows))
	for _, sc := range rows {
		scores = append(scores, toScoreJSON(sc))
	}
	transcript := json.RawMessage(run.Transcript)
	if len(transcript) == 0 {
		transcript = json.RawMessage("[]")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"run": runJSON{
			ID: sum.ID, Persona: sum.Persona, RepeatIndex: sum.RepeatIndex, Status: sum.Status,
			Transcript: transcript, InputTokens: sum.InputTokens, OutputTokens: sum.OutputTokens,
			CostMicrousd: run.CostMicrousd, Error: sum.Error, StartedAt: sum.StartedAt, FinishedAt: sum.FinishedAt,
		},
		"scores": scores,
	})
}

type scoreJSON struct {
	ID            string          `json:"id"`
	RunID         *string         `json:"run_id"`
	PersonaID     string          `json:"persona_id"`
	Validator     string          `json:"validator"`
	Verdict       *string         `json:"verdict"`
	Value         *int32          `json:"value"`
	Reason        string          `json:"reason"`
	Evidence      json.RawMessage `json:"evidence"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	CreatedAt     time.Time       `json:"created_at"`
}

func toScoreJSON(sc store.Score) scoreJSON {
	out := scoreJSON{
		ID: sc.ID.String(), PersonaID: sc.PersonaID.String(), Validator: sc.Validator,
		Verdict: sc.Verdict, Value: sc.Value, Reason: sc.Reason, Evidence: sc.Evidence,
		Model: sc.Model, PromptVersion: sc.PromptVersion, CreatedAt: sc.CreatedAt.Time,
	}
	if sc.RunID.Valid {
		id := sc.RunID.String()
		out.RunID = &id
	}
	if len(out.Evidence) == 0 {
		out.Evidence = json.RawMessage("{}")
	}
	return out
}

func (s *server) retryRun(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	row, ok := s.runOr404(w, r, project.ID)
	if !ok {
		return
	}
	errNotRetryable := errors.New("not retryable")
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		run, err := q.RequeueRun(r.Context(), row.Run.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotRetryable
		}
		if err != nil {
			return err
		}
		if err := q.ReopenRound(r.Context(), run.RoundID); err != nil {
			return err
		}
		// The persona is scored again once this run finishes.
		ids := store.DeletePersonaScoresParams{RoundID: run.RoundID, PersonaID: run.PersonaID}
		if err := q.DeletePersonaScores(r.Context(), ids); err != nil {
			return err
		}
		if err := q.DeletePersonaScoreErrors(r.Context(), store.DeletePersonaScoreErrorsParams(ids)); err != nil {
			return err
		}
		if err := q.ResetPersonaScoring(r.Context(), store.ResetPersonaScoringParams{RoundID: run.RoundID, PersonaID: run.PersonaID}); err != nil {
			return err
		}
		return s.enqueueRuns(r, tx, []pgtype.UUID{run.ID})
	})
	if errors.Is(err, errNotRetryable) {
		writeError(w, http.StatusConflict, "only failed or cancelled runs can be retried")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not retry run")
		return
	}
	if row, ok = s.runOr404(w, r, project.ID); ok {
		writeJSON(w, http.StatusOK, summaryFromRun(row))
	}
}

func (s *server) roundOr404(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID) (roundJSON, bool) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, "round not found")
		return roundJSON{}, false
	}
	row, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: projectID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "round not found")
		return roundJSON{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load round")
		return roundJSON{}, false
	}
	return roundFromGet(row), true
}

func (s *server) runOr404(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID) (store.GetRunInProjectRow, bool) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, "run not found")
		return store.GetRunInProjectRow{}, false
	}
	row, err := s.q.GetRunInProject(r.Context(), store.GetRunInProjectParams{ProjectID: projectID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "run not found")
		return row, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load run")
		return row, false
	}
	return row, true
}

func (s *server) runSummaries(r *http.Request, roundID string) ([]runSummaryJSON, error) {
	var id pgtype.UUID
	_ = id.Scan(roundID)
	rows, err := s.q.ListRunSummaries(r.Context(), id)
	if err != nil {
		return nil, err
	}
	out := make([]runSummaryJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, runSummaryJSON{
			ID: row.ID.String(), RepeatIndex: row.RepeatIndex, Status: row.Status, Turns: row.Turns,
			Persona:     runPersonaJSON{ID: row.PersonaID.String(), Archetype: row.Archetype, Name: row.PersonaName, Face: faceOf(row.FaceSpec)},
			InputTokens: row.InputTokens, OutputTokens: row.OutputTokens, Error: row.Error,
			StartedAt: timePtr(row.StartedAt), FinishedAt: timePtr(row.FinishedAt),
		})
	}
	return out, nil
}
