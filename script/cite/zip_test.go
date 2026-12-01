// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"
)

// repoFile is a tracked file of the repository for modzip.Create.
type repoFile struct{ root, path string }

func (f repoFile) Path() string { return f.path }

func (f repoFile) Lstat() (os.FileInfo, error) {
	return os.Lstat(filepath.Join(f.root, filepath.FromSlash(f.path)))
}

func (f repoFile) Open() (io.ReadCloser, error) {
	return os.Open(filepath.Join(f.root, filepath.FromSlash(f.path)))
}

// TestModuleZip builds the module zip the go command serves from the
// repository's tracked files (decision 91, owner decision 111,
// HM-P3-sup-63): the review notes are their own module (notes/go.mod) and
// stay out, as does held/; CONCEPT.md and docs/reports/ stay in — a
// consumer cites CONCEPT.md.
func TestModuleZip(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	var files []modzip.File
	for _, p := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); err == nil {
			files = append(files, repoFile{root, p})
		}
	}
	var buf bytes.Buffer
	m := module.Version{Path: "sukramj.dev/go-hamapping", Version: "v0.0.0-zip"}
	if err := modzip.Create(&buf, m, files); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	prefix := m.Path + "@" + m.Version + "/"
	concept, reports := false, false
	for _, f := range zr.File {
		name := strings.TrimPrefix(f.Name, prefix)
		switch {
		case strings.HasPrefix(name, "notes/"), strings.HasPrefix(name, "held/"):
			t.Errorf("the module zip holds %s", name)
		case name == "CONCEPT.md":
			concept = true
		case strings.HasPrefix(name, "docs/reports/"):
			reports = true
		}
	}
	if !concept || !reports {
		t.Errorf("the module zip lacks CONCEPT.md (%v) or docs/reports/ (%v)", concept, reports)
	}
	t.Logf("module zip: %d files, %d bytes", len(zr.File), buf.Len())
}
