// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// tools are the pinned tools: the Makefile variable of each version and
// the module path its install names.
var tools = []struct{ variable, path string }{
	{"GOFUMPT_VERSION", "mvdan.cc/gofumpt"},
	{"GOLANGCI_LINT_VERSION", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"},
	{"GOVULNCHECK_VERSION", "golang.org/x/vuln/cmd/govulncheck"},
	{"GOLICENSES_VERSION", "github.com/google/go-licenses"},
}

// TestToolPins: the Makefile is the one pin source of every tool — one
// `<TOOL>_VERSION ?=` line each — and no workflow states a tool version of
// its own (CI runs `make setup`).
func TestToolPins(t *testing.T) {
	mk, err := os.ReadFile("Makefile")
	if err != nil {
		t.Fatal(err)
	}
	workflows, err := filepath.Glob(filepath.Join(".github", "workflows", "*.yml"))
	if err != nil || len(workflows) == 0 {
		t.Fatalf("no workflow found (%v)", err)
	}
	for _, tool := range tools {
		pin := regexp.MustCompile(`(?m)^` + tool.variable + `\s*\?= v[0-9]`)
		if n := len(pin.FindAll(mk, -1)); n != 1 {
			t.Errorf("Makefile: %d lines `%s ?= v…`, want 1", n, tool.variable)
		}
		literal := regexp.MustCompile(`(?m)(^\s*` + tool.variable + `\s*:|` + regexp.QuoteMeta(tool.path) + `@v[0-9])`)
		for _, w := range workflows {
			b, err := os.ReadFile(w) //nolint:gosec // the repository's workflows
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range literal.FindAll(b, -1) {
				t.Errorf("%s: %q states a version of %s: the Makefile is its pin", filepath.ToSlash(w), strings.TrimSpace(string(m)), tool.path)
			}
		}
	}
}
