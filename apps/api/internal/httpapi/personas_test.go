package httpapi

import (
	"net/http"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

func TestPersonasStarterListAndVersions(t *testing.T) {
	e := newProjectsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	slug := e.createProject(member, "Billing bot", httpBot)
	base := "/projects/" + slug + "/personas"

	if code, body := e.do(member, "GET", base, nil); code != http.StatusOK || len(body["personas"].([]any)) != 0 {
		t.Fatalf("empty list: %d %v", code, body)
	}

	code, body := e.do(member, "POST", base+"/starter", nil)
	list, _ := body["personas"].([]any)
	if code != http.StatusCreated || len(list) != 4 {
		t.Fatalf("starter: %d %v", code, body)
	}
	byArch := map[string]map[string]any{}
	for _, item := range list {
		p := item.(map[string]any)
		byArch[p["archetype"].(string)] = p
	}
	walter := byArch["non_technical"]
	v := walter["version"].(map[string]any)
	if walter["face"] != float64(2) || walter["enabled"] != true || v["version"] != float64(1) || v["source"] != "generated" ||
		v["expected"] == "" || len(v["unknown_terms"].([]any)) == 0 {
		t.Errorf("walter = %v", walter)
	}
	if byArch["adversarial"]["enabled"] != false {
		t.Errorf("adversarial should start disabled: %v", byArch["adversarial"])
	}

	// Adding the starter set again adds nothing.
	if _, body := e.do(member, "POST", base+"/starter", nil); len(body["personas"].([]any)) != 4 {
		t.Errorf("starter twice: %v", body)
	}

	id := walter["id"].(string)
	// enabled and name change in place.
	code, body = e.do(member, "PATCH", base+"/"+id, map[string]any{"enabled": false, "name": "Walt"})
	if code != http.StatusOK || body["enabled"] != false || body["name"] != "Walt" || body["current_version"] != float64(1) {
		t.Fatalf("patch meta: %d %v", code, body)
	}
	// A brief edit makes version 2 and keeps the other fields.
	code, body = e.do(member, "PATCH", base+"/"+id, map[string]any{"brief": "You are Walt. Ask about your bill.", "unknown_terms": []string{" portal ", "portal", "app"}})
	v = body["version"].(map[string]any)
	if code != http.StatusOK || body["current_version"] != float64(2) || v["version"] != float64(2) || v["source"] != "edited" ||
		v["brief"] != "You are Walt. Ask about your bill." || v["expected"] == "" || body["face"] != float64(2) {
		t.Fatalf("patch brief: %d %v", code, body)
	}
	if terms := v["unknown_terms"].([]any); len(terms) != 2 || terms[0] != "portal" {
		t.Errorf("terms not cleaned: %v", terms)
	}
}

func TestPersonasCreateAndValidation(t *testing.T) {
	e := newProjectsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	other := auth.Principal{UserID: e.user, WorkspaceID: e.wsB, Role: "owner"}
	slug := e.createProject(member, "Bot", httpBot)
	base := "/projects/" + slug + "/personas"

	good := map[string]any{"archetype": "changes_mind", "name": "Sam", "face": 6, "brief": "You are Sam. You change your mind.", "expected": "Stops when asked."}
	code, body := e.do(member, "POST", base, good)
	if code != http.StatusCreated || body["archetype"] != "changes_mind" || body["version"].(map[string]any)["source"] != "edited" {
		t.Fatalf("create: %d %v", code, body)
	}
	id := body["id"].(string)

	for name, tc := range map[string]struct {
		body  map[string]any
		field string
	}{
		"bad archetype":  {map[string]any{"archetype": "Changes Mind", "name": "S", "face": 6, "brief": "x"}, "archetype"},
		"face not drawn": {map[string]any{"archetype": "x", "name": "S", "face": 27, "brief": "x"}, "face"},
		"no brief":       {map[string]any{"archetype": "x", "name": "S", "face": 6}, "brief"},
		"no name":        {map[string]any{"archetype": "x", "face": 6, "brief": "x"}, "name"},
	} {
		code, body := e.do(member, "POST", base, tc.body)
		if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || fields[tc.field] == nil {
			t.Errorf("%s: %d %v, want 400 on %s", name, code, body, tc.field)
		}
	}

	if code, _ := e.do(viewer, "POST", base, good); code != http.StatusForbidden {
		t.Errorf("viewer create: %d", code)
	}
	if code, _ := e.do(viewer, "PATCH", base+"/"+id, map[string]any{"enabled": false}); code != http.StatusForbidden {
		t.Errorf("viewer patch: %d", code)
	}
	if code, _ := e.do(viewer, "GET", base, nil); code != http.StatusOK {
		t.Errorf("viewer list: %d", code)
	}
	if code, _ := e.do(other, "GET", base, nil); code != http.StatusNotFound {
		t.Errorf("other workspace: %d, want 404", code)
	}
	if code, _ := e.do(member, "PATCH", base+"/not-a-uuid", map[string]any{"enabled": false}); code != http.StatusNotFound {
		t.Errorf("bad id: %d", code)
	}
	if code, _ := e.do(member, "PATCH", base+"/00000000-0000-0000-0000-000000000000", map[string]any{"enabled": false}); code != http.StatusNotFound {
		t.Errorf("unknown id: %d", code)
	}
	if code, _ := e.do(member, "PATCH", base+"/"+id, map[string]any{"brief": ""}); code != http.StatusBadRequest {
		t.Errorf("empty brief: %d", code)
	}
}
