package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// The faces drawn so far (packages/faces). A persona must use one.
var faceIDs = jobs.Faces

const (
	maxPersonaName   = 60
	maxArchetype     = 40
	maxBrief         = 8000
	maxUnknownTerms  = 50
	maxUnknownTerm   = 60
	maxPersonaBodyKB = 64
)

var archetypeRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type personaVersionJSON struct {
	Version      int32           `json:"version"`
	Brief        string          `json:"brief"`
	Expected     string          `json:"expected"`
	Traits       json.RawMessage `json:"traits"`
	UnknownTerms []string        `json:"unknown_terms"`
	Source       string          `json:"source"`
	CreatedAt    time.Time       `json:"created_at"`
}

type personaJSON struct {
	ID             string             `json:"id"`
	Archetype      string             `json:"archetype"`
	Name           string             `json:"name"`
	Face           int                `json:"face"`
	Enabled        bool               `json:"enabled"`
	CurrentVersion int32              `json:"current_version"`
	Version        personaVersionJSON `json:"version"`
}

type faceSpec struct {
	Face int `json:"face"`
}

func toPersonaJSON(p store.Persona, v store.PersonaVersion) personaJSON {
	var fs faceSpec
	_ = json.Unmarshal(v.FaceSpec, &fs)
	traits := json.RawMessage(v.Traits)
	if len(traits) == 0 {
		traits = json.RawMessage("{}")
	}
	return personaJSON{
		ID: p.ID.String(), Archetype: p.Archetype, Name: p.Name, Face: fs.Face,
		Enabled: p.Enabled, CurrentVersion: p.CurrentVersion,
		Version: personaVersionJSON{
			Version: v.Version, Brief: v.Brief, Expected: v.Expected, Traits: traits,
			UnknownTerms: v.UnknownTerms, Source: v.Source, CreatedAt: v.CreatedAt.Time,
		},
	}
}

// loadProject resolves {slug} in the caller's workspace, writing 409/404/500
// itself when it can't. write=true also requires a role that can write.
func (s *server) loadProject(w http.ResponseWriter, r *http.Request, write bool) (store.Project, auth.Principal, bool) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return store.Project{}, p, false
	}
	if write && !p.CanWrite() {
		writeError(w, http.StatusForbidden, "viewers can't change projects")
		return store.Project{}, p, false
	}
	project, err := s.q.GetProjectBySlug(r.Context(), store.GetProjectBySlugParams{
		WorkspaceID: p.WorkspaceID, Slug: chi.URLParam(r, "slug"),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "project not found")
		return project, p, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load project")
		return project, p, false
	}
	if p.IsToken() && project.ID.String() != p.TokenProjectID {
		writeError(w, http.StatusNotFound, "project not found")
		return project, p, false
	}
	return project, p, true
}

func (s *server) listPersonas(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	out, err := s.personaList(r.Context(), s.q, project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list personas")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"personas": out})
}

func (s *server) personaList(ctx context.Context, q *store.Queries, projectID pgtype.UUID) ([]personaJSON, error) {
	rows, err := q.ListPersonas(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]personaJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPersonaJSON(row.Persona, row.PersonaVersion))
	}
	return out, nil
}

type createPersonaRequest struct {
	Archetype    string   `json:"archetype"`
	Name         string   `json:"name"`
	Face         int      `json:"face"`
	Brief        string   `json:"brief"`
	Expected     string   `json:"expected"`
	UnknownTerms []string `json:"unknown_terms"`
}

func (s *server) createPersona(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var req createPersonaRequest
	if !decodeBody(w, r, &req, maxPersonaBodyKB<<10) {
		return
	}
	req.Archetype, req.Name = strings.TrimSpace(req.Archetype), strings.TrimSpace(req.Name)
	req.Brief, req.Expected = strings.TrimSpace(req.Brief), strings.TrimSpace(req.Expected)
	fields := map[string]string{}
	if !archetypeRe.MatchString(req.Archetype) || len(req.Archetype) > maxArchetype {
		fields["archetype"] = "lowercase letters, digits and underscores, starting with a letter"
	}
	if !slices.Contains(faceIDs, req.Face) {
		fields["face"] = fmt.Sprintf("one of %v", faceIDs)
	}
	validateName(fields, req.Name)
	validateBrief(fields, "brief", req.Brief, true)
	validateBrief(fields, "expected", req.Expected, false)
	terms, msg := cleanTerms(req.UnknownTerms)
	if msg != "" {
		fields["unknown_terms"] = msg
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid persona", "fields": fields})
		return
	}

	var out personaJSON
	err := s.inTx(r.Context(), func(q *store.Queries) error {
		var err error
		out, err = insertPersona(r.Context(), q, project.ID, p.UserID, newPersona{
			archetype: req.Archetype, name: req.Name, face: req.Face, enabled: true,
			brief: req.Brief, expected: req.Expected, terms: terms, source: "edited",
		})
		return err
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create persona")
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *server) addStarterPersonas(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var out []personaJSON
	err := s.inTx(r.Context(), func(q *store.Queries) error {
		have, err := q.ListPersonaArchetypes(r.Context(), project.ID)
		if err != nil {
			return err
		}
		for _, sp := range starterPersonas {
			if slices.Contains(have, sp.archetype) {
				continue
			}
			if _, err := insertPersona(r.Context(), q, project.ID, p.UserID, sp); err != nil {
				return err
			}
		}
		out, err = s.personaList(r.Context(), q, project.ID)
		return err
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not add starter personas")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"personas": out})
}

type updatePersonaRequest struct {
	Enabled      *bool     `json:"enabled"`
	Name         *string   `json:"name"`
	Brief        *string   `json:"brief"`
	Expected     *string   `json:"expected"`
	UnknownTerms *[]string `json:"unknown_terms"`
}

func (s *server) updatePersona(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, "persona not found")
		return
	}
	var req updatePersonaRequest
	if !decodeBody(w, r, &req, maxPersonaBodyKB<<10) {
		return
	}
	fields := map[string]string{}
	if req.Name != nil {
		*req.Name = strings.TrimSpace(*req.Name)
		validateName(fields, *req.Name)
	}
	if req.Brief != nil {
		*req.Brief = strings.TrimSpace(*req.Brief)
		validateBrief(fields, "brief", *req.Brief, true)
	}
	if req.Expected != nil {
		*req.Expected = strings.TrimSpace(*req.Expected)
		validateBrief(fields, "expected", *req.Expected, false)
	}
	var terms []string
	if req.UnknownTerms != nil {
		var msg string
		if terms, msg = cleanTerms(*req.UnknownTerms); msg != "" {
			fields["unknown_terms"] = msg
		}
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid persona", "fields": fields})
		return
	}

	var out personaJSON
	err := s.inTx(r.Context(), func(q *store.Queries) error {
		cur, err := q.LockPersonaVersion(r.Context(), store.LockPersonaVersionParams{ProjectID: project.ID, ID: id})
		if err != nil {
			return err
		}
		upd := store.UpdatePersonaParams{ID: id, Enabled: req.Enabled, Name: req.Name}
		if req.Brief != nil || req.Expected != nil || req.UnknownTerms != nil {
			next := store.CreatePersonaVersionParams{
				PersonaID: id, Version: cur.Version + 1, Brief: cur.Brief, Expected: cur.Expected,
				Traits: cur.Traits, UnknownTerms: cur.UnknownTerms, FaceSpec: cur.FaceSpec,
				Source: "edited", CreatedBy: &p.UserID,
			}
			if req.Brief != nil {
				next.Brief = *req.Brief
			}
			if req.Expected != nil {
				next.Expected = *req.Expected
			}
			if req.UnknownTerms != nil {
				next.UnknownTerms = terms
			}
			if _, err := q.CreatePersonaVersion(r.Context(), next); err != nil {
				return err
			}
			upd.CurrentVersion = &next.Version
		}
		if err := q.UpdatePersona(r.Context(), upd); err != nil {
			return err
		}
		row, err := q.GetPersona(r.Context(), store.GetPersonaParams{ProjectID: project.ID, ID: id})
		out = toPersonaJSON(row.Persona, row.PersonaVersion)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "persona not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update persona")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type newPersona struct {
	archetype, name string
	face            int
	enabled         bool
	brief, expected string
	terms           []string
	source          string
}

func insertPersona(ctx context.Context, q *store.Queries, projectID pgtype.UUID, userID string, np newPersona) (personaJSON, error) {
	persona, err := q.CreatePersona(ctx, store.CreatePersonaParams{
		ProjectID: projectID, Archetype: np.archetype, Name: np.name, Enabled: np.enabled,
	})
	if err != nil {
		return personaJSON{}, err
	}
	face, _ := json.Marshal(faceSpec{Face: np.face})
	terms := np.terms
	if terms == nil {
		terms = []string{}
	}
	v, err := q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
		PersonaID: persona.ID, Version: 1, Brief: np.brief, Expected: np.expected,
		Traits: []byte("{}"), UnknownTerms: terms, FaceSpec: face, Source: np.source, CreatedBy: &userID,
	})
	if err != nil {
		return personaJSON{}, err
	}
	return toPersonaJSON(persona, v), nil
}

// inTx runs fn in a transaction and commits when it returns nil.
func (s *server) inTx(ctx context.Context, fn func(q *store.Queries) error) error {
	return s.inTxTx(ctx, func(q *store.Queries, _ pgx.Tx) error { return fn(q) })
}

// inTxTx is inTx for code that also needs the transaction itself (River inserts).
func (s *server) inTxTx(ctx context.Context, fn func(q *store.Queries, tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := fn(s.q.WithTx(tx), tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// decodeBody reads a JSON body, rejecting unknown fields, and writes 400 itself.
func decodeBody(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	dec := json.NewDecoder(io.LimitReader(r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func validateName(fields map[string]string, name string) {
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		fields["name"] = "required"
	case n > maxPersonaName:
		fields["name"] = fmt.Sprintf("at most %d characters", maxPersonaName)
	}
}

func validateBrief(fields map[string]string, key, text string, required bool) {
	switch n := utf8.RuneCountInString(text); {
	case n == 0 && required:
		fields[key] = "required"
	case n > maxBrief:
		fields[key] = fmt.Sprintf("at most %d characters", maxBrief)
	}
}

// cleanTerms trims, drops empties and duplicates, and checks the limits.
func cleanTerms(in []string) ([]string, string) {
	out := []string{}
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t == "" || slices.Contains(out, t) {
			continue
		}
		if utf8.RuneCountInString(t) > maxUnknownTerm {
			return nil, fmt.Sprintf("each term at most %d characters", maxUnknownTerm)
		}
		out = append(out, t)
	}
	if len(out) > maxUnknownTerms {
		return nil, fmt.Sprintf("at most %d terms", maxUnknownTerms)
	}
	return out, ""
}
