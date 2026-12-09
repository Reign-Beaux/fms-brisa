package app

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestOpenAPI(t *testing.T) {
	a, err := New(context.Background(), devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	files, err := filepath.Glob("../../api/features/*.openapi.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("contracts: %v", err)
	}
	routes := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Paths map[string]map[string]any `yaml:"paths"`
		}
		if err = yaml.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		for path, ops := range doc.Paths {
			for method := range ops {
				switch strings.ToLower(method) {
				case "get", "post", "put", "patch", "delete", "head", "options", "trace":
					routes[strings.ToUpper(method)+" "+path] = true
				}
			}
		}
	}
	for _, pattern := range a.Routes() {
		if !routes[pattern] {
			t.Errorf("missing contract: %s", pattern)
		}
		delete(routes, pattern)
		parts := strings.SplitN(pattern, " ", 2)
		_, matched := a.Mux().Handler(httptest.NewRequest(parts[0], parts[1], nil))
		if matched != pattern {
			t.Errorf("%s resolves to %s", pattern, matched)
		}
	}
	for pattern := range routes {
		t.Errorf("missing route: %s", pattern)
	}
}
