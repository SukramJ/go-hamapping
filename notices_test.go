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

// directRequires are the direct requires of go.mod, module → version.
func directRequires(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	block := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "require (":
			block = true
			continue
		case block && line == ")":
			block = false
			continue
		case strings.HasPrefix(line, "require "):
			line = strings.TrimPrefix(line, "require ")
		case !block:
			continue
		}
		if strings.HasPrefix(line, "//") || strings.Contains(line, "// indirect") {
			continue
		}
		if f := strings.Fields(line); len(f) >= 2 {
			out[f[0]] = f[1]
		}
	}
	return out
}

// TestNoticesNameEveryDirectRequire: each direct require of go.mod has a
// section of THIRD-PARTY-NOTICES.md ("### ...") that names its module and
// its version, each in backticks (`module`, `version`). A dependency bump
// is red until the notices follow it (CLAUDE.md: a further dependency
// updates the notices).
func TestNoticesNameEveryDirectRequire(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(".", "THIRD-PARTY-NOTICES.md"))
	if err != nil {
		t.Fatal(err)
	}
	sections := regexp.MustCompile(`(?m)^### `).Split(string(b), -1)
	reqs := directRequires(t)
	if len(reqs) < 4 {
		t.Fatalf("go.mod has %d direct requires, want at least 4: the parse is wrong", len(reqs))
	}
	for mod, ver := range reqs {
		found := false
		for _, s := range sections {
			if strings.Contains(s, "`"+mod+"`") && strings.Contains(s, "`"+ver+"`") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("THIRD-PARTY-NOTICES.md has no section naming `%s` and `%s`", mod, ver)
		}
	}
}
