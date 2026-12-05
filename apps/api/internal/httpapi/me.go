package httpapi

import (
	"net/http"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

type meWorkspace struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Slug *string `json:"slug"`
	Role string  `json:"role"`
}

type meResponse struct {
	User struct {
		ID       string  `json:"id"`
		Email    *string `json:"email"`
		Name     *string `json:"name"`
		ImageURL *string `json:"image_url"`
	} `json:"user"`
	Workspace *meWorkspace `json:"workspace"`
}

// me returns the signed-in user and active workspace as the API sees them.
// The web app uses it to confirm the whole auth chain works end to end.
func (s *server) me(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())

	u, err := s.q.GetUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load user")
		return
	}
	var resp meResponse
	resp.User.ID, resp.User.Email, resp.User.Name, resp.User.ImageURL = u.ID, u.Email, u.Name, u.ImageUrl

	if p.WorkspaceID != "" {
		ws, err := s.q.GetWorkspace(r.Context(), p.WorkspaceID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load workspace")
			return
		}
		resp.Workspace = &meWorkspace{ID: ws.ID, Name: ws.Name, Slug: ws.Slug, Role: p.Role}
	}
	writeJSON(w, http.StatusOK, resp)
}
