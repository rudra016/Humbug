package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/models"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/analyze"
)

// getPersonaLibrary lists the library presets (docs/api.md, Persona library).
func (s *server) getPersonaLibrary(w http.ResponseWriter, r *http.Request) {
	if _, ok := workspacePrincipal(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"presets": analyze.Library})
}

// addLibraryPersonas queues writing the chosen presets for the project, from
// its profile.
func (s *server) addLibraryPersonas(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var req struct {
		Faces []int `json:"faces"`
	}
	if !decodeBody(w, r, &req, 4<<10) {
		return
	}
	rows, err := s.q.ListPersonas(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load personas")
		return
	}
	var used, unknown, dup []string
	seen := map[int]bool{}
	for _, f := range req.Faces {
		switch _, inLibrary := analyze.PresetByFace(f); {
		case !inLibrary:
			unknown = append(unknown, fmt.Sprint(f))
		case seen[f]:
			dup = append(dup, fmt.Sprint(f))
		case slices.ContainsFunc(rows, func(row store.ListPersonasRow) bool { return jobs.FaceOf(row.PersonaVersion.FaceSpec) == f }):
			used = append(used, fmt.Sprint(f))
		}
		seen[f] = true
	}
	switch {
	case len(req.Faces) == 0:
		s.invalidLibrary(w, "faces", "choose at least one preset")
	case len(req.Faces) > len(analyze.Library):
		s.invalidLibrary(w, "faces", fmt.Sprintf("at most %d", len(analyze.Library)))
	case len(unknown) > 0:
		s.invalidLibrary(w, "faces", "not in the library: "+strings.Join(unknown, ", "))
	case len(dup) > 0:
		s.invalidLibrary(w, "faces", "listed twice: "+strings.Join(dup, ", "))
	case len(used) > 0:
		s.invalidLibrary(w, "faces", "already in this project: "+strings.Join(used, ", "))
	default:
		s.queuePersonas(w, r, project, p.UserID, jobs.PersonasArgs{Faces: req.Faces})
	}
}

// rewriteLibraryPersonas queues new versions of the project's personas,
// written from its latest profile.
func (s *server) rewriteLibraryPersonas(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	rows, err := s.q.ListPersonas(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load personas")
		return
	}
	if !slices.ContainsFunc(rows, func(row store.ListPersonasRow) bool {
		_, ok := analyze.PresetByFace(jobs.FaceOf(row.PersonaVersion.FaceSpec))
		return ok
	}) {
		s.invalidLibrary(w, "personas", "this project has no library personas to rewrite")
		return
	}
	s.queuePersonas(w, r, project, p.UserID, jobs.PersonasArgs{Rewrite: true})
}

func (s *server) invalidLibrary(w http.ResponseWriter, field, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request", "fields": map[string]string{field: msg}})
}

// queuePersonas checks the project has a profile and a model for writing,
// and queues the job: 202.
func (s *server) queuePersonas(w http.ResponseWriter, r *http.Request, project store.Project, userID string, args jobs.PersonasArgs) {
	if len(project.BotProfile) == 0 {
		s.invalidLibrary(w, "profile", "analyze the bot first: personas are written from its profile")
		return
	}
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, project.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check provider keys")
		return
	}
	m, ok := s.cfg.Models.Pick(allowance.Plan, models.Analysis, hasKey(sources), nil)
	if !ok {
		s.invalidLibrary(w, "model", noKeyProblem(s, allowance, models.Analysis))
		return
	}
	args.ProjectID = project.ID.String()
	args.Model, _ = json.Marshal(asCaller(m))
	args.CreatedBy = &userID
	opts := args.InsertOpts()
	if s.jobQueue != "" {
		opts.Queue = s.jobQueue
	}
	if _, err := s.jobs.Insert(r.Context(), args, &opts); err != nil {
		writeError(w, http.StatusInternalServerError, "could not queue the personas")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"queued": true, "faces": args.Faces, "rewrite": args.Rewrite})
}
