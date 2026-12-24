// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// profile is a profile of two test binaries: the root's block a is
// covered by the second binary only, rows_gen.go is half covered.
const profile = `mode: set
sukramj.dev/go-hamapping/plan.go:1.1,2.2 3 0
sukramj.dev/go-hamapping/plan.go:3.1,4.2 1 1
sukramj.dev/go-hamapping/rows_gen.go:1.1,2.2 2 1
sukramj.dev/go-hamapping/rows_gen.go:3.1,4.2 2 0
sukramj.dev/go-hamapping/internal/gen/gen.go:1.1,2.2 4 1
mode: set
sukramj.dev/go-hamapping/plan.go:1.1,2.2 3 1
`

func check(t *testing.T, prof, floors string) (code int, output string) {
	t.Helper()
	dir := t.TempDir()
	p, f := filepath.Join(dir, "profile"), filepath.Join(dir, "floors")
	if err := os.WriteFile(p, []byte(prof), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(floors), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code = run(p, f, &out, &errOut)
	return code, out.String() + errOut.String()
}

func TestRun(t *testing.T) {
	for _, c := range []struct {
		name, prof, floors string
		code               int
		want               string
	}{
		{
			name:   "merged across binaries, a file under its own key",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 50\ninternal/gen 100\n",
			code:   0,
			want:   "./rows_gen.go                  50.0%  floor  50.0%",
		},
		{
			name:   "a file below its floor",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 51\ninternal/gen 100\n",
			code:   1,
			want:   "✗ ./rows_gen.go",
		},
		{
			name:   "without the file key the package counts it",
			prof:   profile,
			floors: ". 100\ninternal/gen 100\n",
			code:   1,
			want:   "75.0%  floor 100.0%",
		},
		{
			name:   "a package without a floor line",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 50\n",
			code:   1,
			want:   "✗ internal/gen                  100.0%  no floor line",
		},
		{
			name:   "an excluded package",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 50\ninternal/gen exclude the generator's own test\n",
			code:   0,
			want:   "excluded: the generator's own test",
		},
		{
			name:   "a floor line without statements",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 50\ninternal/gen 100\ninternal/gone 10\n",
			code:   1,
			want:   "✗ internal/gone",
		},
		{
			name:   "a duplicate floor line",
			prof:   profile,
			floors: ". 100\n./rows_gen.go 50\ninternal/gen 100\n. 0\n",
			code:   2,
			want:   ". is named twice",
		},
		{
			name:   "a floor line without a number",
			prof:   profile,
			floors: ". high\n",
			code:   2,
			want:   `floors line ". high"`,
		},
		{
			name:   "a floor above 100",
			prof:   profile,
			floors: ". 101\n",
			code:   2,
			want:   `floors line ". 101"`,
		},
		{
			name:   "exclude without a reason",
			prof:   profile,
			floors: ". exclude\n",
			code:   2,
			want:   `floors line ". exclude"`,
		},
		{
			name:   "a profile key without a colon",
			prof:   "mode: set\nsukramj.dev/go-hamapping/plan.go 1 1\n",
			floors: ". 0\n",
			code:   2,
			want:   "profile line",
		},
		{
			name:   "a profile line with a bad count",
			prof:   "mode: set\nsukramj.dev/go-hamapping/plan.go:1.1,2.2 1 x\n",
			floors: ". 0\n",
			code:   2,
			want:   "profile line",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out := check(t, c.prof, c.floors)
			if code != c.code || !strings.Contains(out, c.want) {
				t.Fatalf("exit %d, want %d; output:\n%s\nwant it to contain %q", code, c.code, out, c.want)
			}
		})
	}
}

func TestRunMissingFiles(t *testing.T) {
	var out bytes.Buffer
	if code := run(filepath.Join(t.TempDir(), "none"), "floors.txt", &out, &out); code != 2 {
		t.Fatalf("missing profile: exit %d, want 2", code)
	}
	p := filepath.Join(t.TempDir(), "profile")
	if err := os.WriteFile(p, []byte(profile), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run(p, filepath.Join(t.TempDir(), "none"), &out, &out); code != 2 {
		t.Fatalf("missing floors: exit %d, want 2", code)
	}
}

// TestFloorsFileParses holds the committed floors file.
func TestFloorsFileParses(t *testing.T) {
	f, err := readFloors("floors.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["./rows_gen.go"]; !ok {
		t.Fatal("floors.txt counts rows_gen.go with its package")
	}
}
