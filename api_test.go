package spec

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Every $ref in openapi.json must resolve, inside it or into a schema file,
// and every path parameter must be declared.
func TestOpenAPI(t *testing.T) {
	api := readJSON(t, "openapi.json")
	walkRefs(api, func(ref string) {
		file, frag, _ := strings.Cut(ref, "#")
		doc := api
		if file != "" {
			doc = readJSON(t, file)
		}
		if _, ok := pointer(doc, frag); !ok {
			t.Errorf("$ref %s does not resolve", ref)
		}
	})

	if url := api.(map[string]any)["servers"].([]any)[0].(map[string]any)["url"].(string); !strings.HasSuffix(url, "/api/v1") {
		t.Errorf("server url %s does not end in /api/v1", url)
	}

	for path, item := range api.(map[string]any)["paths"].(map[string]any) {
		declared := map[string]bool{}
		var params []any
		params, _ = item.(map[string]any)["parameters"].([]any)
		if get, ok := item.(map[string]any)["get"].(map[string]any); ok {
			more, _ := get["parameters"].([]any)
			params = append(params, more...)
		}
		for _, p := range params {
			m := p.(map[string]any)
			if ref, ok := m["$ref"].(string); ok {
				r, _ := pointer(api, strings.TrimPrefix(ref, "#"))
				m = r.(map[string]any)
			}
			if m["in"] == "path" {
				declared[m["name"].(string)] = true
			}
		}
		for _, name := range regexp.MustCompile(`\{([^}]+)\}`).FindAllStringSubmatch(path, -1) {
			if !declared[name[1]] {
				t.Errorf("%s: path parameter %s is not declared", path, name[1])
			}
			delete(declared, name[1])
		}
		for name := range declared {
			t.Errorf("%s: declares path parameter %s it does not have", path, name)
		}
	}
}

func readJSON(t *testing.T, name string) any {
	t.Helper()
	data, err := fs.ReadFile(FS, name)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

func walkRefs(v any, f func(string)) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, ok := x.(string); ok && k == "$ref" {
				f(s)
			} else {
				walkRefs(x, f)
			}
		}
	case []any:
		for _, x := range v {
			walkRefs(x, f)
		}
	}
}

// pointer resolves a JSON pointer (RFC 6901) such as /$defs/identifier.
func pointer(v any, p string) (any, bool) {
	if p == "" {
		return v, true
	}
	for _, tok := range strings.Split(strings.TrimPrefix(p, "/"), "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch x := v.(type) {
		case map[string]any:
			var ok bool
			if v, ok = x[tok]; !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}
