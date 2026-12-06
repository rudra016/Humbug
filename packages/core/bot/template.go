package bot

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)
	envVar      = regexp.MustCompile(`\$\{(\w+)\}`)
	pathPart    = regexp.MustCompile(`[^.\[\]]+|\[-?\d*\]`)
)

// fill replaces {{name}} placeholders in a JSON template (as decoded by
// encoding/json). A string that is only a placeholder keeps the value's type,
// so "{{history}}" becomes a list and "{{turn}}" a number.
func fill(tmpl any, vars map[string]any) any {
	switch t := tmpl.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, v := range t {
			out[k] = fill(v, vars)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, v := range t {
			out[i] = fill(v, vars)
		}
		return out
	case string:
		if m := placeholder.FindStringSubmatch(t); m != nil && m[0] == t {
			if v, ok := vars[m[1]]; ok {
				return v
			}
			return ""
		}
		return fillString(t, vars, nil)
	default:
		return tmpl
	}
}

// fillString replaces placeholders inside a string; escape (if set) is applied
// to each inserted value.
func fillString(s string, vars map[string]any, escape func(string) string) string {
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		v, ok := vars[m[2:len(m)-2]]
		if !ok {
			return ""
		}
		text := toText(v)
		if escape != nil {
			text = escape(text)
		}
		return text
	})
}

// fillURL fills a URL template, escaping inserted values so a caller message
// can't add query parameters or path segments.
func fillURL(s string, vars map[string]any) string {
	return fillString(s, vars, func(v string) string {
		return strings.ReplaceAll(url.QueryEscape(v), "+", "%20")
	})
}

// expandEnv replaces ${NAME} in every string of a decoded JSON value. It runs
// once, on the config, before any caller text is inserted, so a ${...} in a
// persona's message is never expanded.
// found collects the values it put in, so replies can be redacted.
func expandEnv(v any, env func(string) (string, bool), missing map[string]bool, found map[string]string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = expandEnv(x, env, missing, found)
		}
		return t
	case []any:
		for i, x := range t {
			t[i] = expandEnv(x, env, missing, found)
		}
		return t
	case string:
		return expandEnvString(t, env, missing, found)
	default:
		return v
	}
}

func expandEnvString(s string, env func(string) (string, bool), missing map[string]bool, found map[string]string) string {
	return envVar.ReplaceAllStringFunc(s, func(m string) string {
		name := m[2 : len(m)-1]
		if env != nil {
			if val, ok := env(name); ok {
				found[name] = val
				return val
			}
		}
		missing[name] = true
		return ""
	})
}

func missingList(missing map[string]bool) string {
	names := make([]string, 0, len(missing))
	for n := range missing {
		names = append(names, "${"+n+"}")
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// getPath returns the values at a dotted path: "a.b", "items[0].text",
// "messages[].text" ([] walks a list, [-1] counts from the end). An empty
// path is the whole value.
func getPath(data any, path string) []any {
	values := []any{data}
	for _, part := range pathPart.FindAllString(path, -1) {
		var found []any
		for _, v := range values {
			switch {
			case part == "[]":
				if list, ok := v.([]any); ok {
					found = append(found, list...)
				}
			case strings.HasPrefix(part, "["):
				list, ok := v.([]any)
				i, err := strconv.Atoi(part[1 : len(part)-1])
				if !ok || err != nil {
					continue
				}
				if i < 0 {
					i += len(list)
				}
				if i >= 0 && i < len(list) {
					found = append(found, list[i])
				}
			default:
				if m, ok := v.(map[string]any); ok {
					if x, ok := m[part]; ok {
						found = append(found, x)
					}
				}
			}
		}
		values = found
	}
	return values
}

// truthy follows Python's rules, which the skill's bot.json "ends" relies on.
func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	default:
		return true
	}
}

func anyTruthy(vs []any) bool {
	return slices.ContainsFunc(vs, truthy)
}

func toText(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// SecretNames lists the ${NAME} references in a bot config, sorted and
// without duplicates.
func SecretNames(raw []byte) []string {
	var names []string
	for _, m := range envVar.FindAllSubmatch(raw, -1) {
		names = append(names, string(m[1]))
	}
	slices.Sort(names)
	return slices.Compact(names)
}
