// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
)

// memTree is a tree of files with their line counts.
type memTree map[string]int

func (m memTree) files() []string {
	out := make([]string, 0, len(m))
	for p := range m {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func (m memTree) lines(p string) (int, error) { return m[p], nil }

// fakeEnv: go-fabric v0.31.0 with two files, matter.js and the hub with
// one each, this repository with one.
func fakeEnv() *env {
	return &env{
		versions: map[string]string{"go-fabric": "v0.31.0", "go-ha-catalog": "v0.5.0", "go-hamqtt": "v0.42.0"},
		trees: map[string]tree{
			"go-fabric": memTree{
				"cluster/lock/doorlock_server.go":         1100,
				"cluster/spec/onoff/definition_gen.go":    345,
				"cluster/spec/doorlock/definition_gen.go": 900,
			},
			"go-ha-catalog":             memTree{"data/mqtt.json": 7199},
			"go-hamqtt":                 memTree{"model/entity.go": 120},
			"matter.js":                 memTree{"packages/node/src/behaviors/window-covering/WindowCoveringServer.ts": 654},
			"home-assistant-matter-hub": memTree{"packages/backend/src/matter/endpoints/legacy/lock/bringup.test.ts": 161},
			"":                          memTree{"rowports.go": 120},
		},
	}
}

// problems checks one file's text against e: each recognised citation's
// "path:spans: problem" ("ok" when it holds).
func problems(t *testing.T, e *env, name, src string) []string {
	t.Helper()
	blocks, err := fileBlocks(name, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, b := range blocks {
		for _, c := range cites(name, b, e) {
			p := check(c, e)
			if p == "" {
				p = "ok"
			}
			out = append(out, c.path+colonSpans(c.spans)+": "+p)
		}
	}
	return out
}

func TestForms(t *testing.T) {
	e := fakeEnv()
	for _, c := range []struct {
		name, file, src string
		want            []string
	}{
		{
			"inside", "x.md", "go-fabric `cluster/spec/onoff/definition_gen.go:290-342` at v0.31.0.",
			[]string{"cluster/spec/onoff/definition_gen.go:290-342: ok"},
		},
		{
			"a span one past the end", "x.md", "go-fabric `cluster/spec/onoff/definition_gen.go:290-346` at v0.31.0.",
			[]string{"cluster/spec/onoff/definition_gen.go:290-346: lines 290-346 are not in cluster/spec/onoff/definition_gen.go (345 lines) in go-fabric at v0.31.0"},
		},
		{
			"an older version", "rows/x.yaml", "  - go-fabric cluster/spec/onoff/definition_gen.go:290-342 @v0.18.0 (x)\n",
			[]string{"cluster/spec/onoff/definition_gen.go:290-342: names v0.18.0, the pin of go-fabric is v0.31.0"},
		},
		{
			"a missing file", "x.md", "go-fabric `cluster/onoff/gone.go:1-2` at v0.31.0.",
			[]string{"cluster/onoff/gone.go:1-2: not one file in go-fabric at v0.31.0"},
		},
		{
			"no pin", "x.md", "go-fabric `cluster/spec/onoff/definition_gen.go:290-342`.",
			[]string{"cluster/spec/onoff/definition_gen.go:290-342: names no pin"},
		},
		{
			"a second matter.js pin", "x.md", "matter.js `packages/node/src/behaviors/window-covering/WindowCoveringServer.ts:601-606` at `db021da0`.",
			[]string{"packages/node/src/behaviors/window-covering/WindowCoveringServer.ts:601-606: names db021da0, the pin of matter.js is 862ad75f"},
		},
		{
			"a second core pin", "x.md", "`homeassistant/components/light/entity.py:1-2` at 2026.10.3.",
			[]string{"homeassistant/components/light/entity.py:1-2: names 2026.10.3, the pin of home-assistant/core is 2026.11.3"},
		},
		{
			// HM-P3-cite-107: a follow-on cites the last path before it.
			"a follow-on after another path", "x.md",
			"go-fabric `cluster/lock/doorlock_server.go:672-690` at v0.31.0; matter-hub\n" +
				"(`legacy/lock/bringup.test.ts:126-141` at `664575a`), read at every read\n(`:644-662`).",
			[]string{
				"cluster/lock/doorlock_server.go:672-690: ok",
				"legacy/lock/bringup.test.ts:126-141,644-662: lines 644-662 are not in packages/backend/src/matter/endpoints/legacy/lock/bringup.test.ts (161 lines) in home-assistant-matter-hub at 664575a",
			},
		},
		{
			"a pin wrapped onto the next comment line", "x.go",
			"package x\n\n// The server (go-fabric cluster/lock/doorlock_server.go:672-690\n// @v0.31.0) reads it.\nvar X int\n",
			[]string{"cluster/lock/doorlock_server.go:672-690: ok"},
		},
		{
			"one pin after a list", "x.md",
			"(`cluster/lock/doorlock_server.go:1-2`, `cluster/spec/onoff/definition_gen.go:3` at v0.31.0)",
			[]string{"cluster/lock/doorlock_server.go:1-2: ok", "cluster/spec/onoff/definition_gen.go:3: ok"},
		},
		{
			// HM-P3-cite-105: a bare name of many files.
			"a bare name that does not resolve", "x.md", "(`definition_gen.go:96` at v0.31.0)",
			[]string{"definition_gen.go:96: a module: v0.31.0: no module named before it, and 0 of go-fabric, go-ha-catalog and go-hamqtt have the path"},
		},
		{
			"a bare name after its full path", "x.md",
			"(`cluster/spec/onoff/definition_gen.go:96, 245` at v0.31.0); with Tilt (`definition_gen.go:120` at v0.31.0)",
			[]string{"cluster/spec/onoff/definition_gen.go:96,245: ok", "cluster/spec/onoff/definition_gen.go:120: ok"},
		},
		{
			// HM-P3-cite-112: this repository's file against the working tree.
			"this repository", "x.md", "reaches Home Assistant (`rowports.go:86-106`), and (`rowports.go:119-121`).",
			[]string{"rowports.go:86-106: ok", "rowports.go:119-121: lines 119-121 are not in rowports.go (120 lines) in the working tree"},
		},
		{
			"a section of a file", "rows/x.yaml", "  - go-hamqtt model/entity.go section 2 @v0.38.0 (x)\n",
			[]string{"model/entity.go: names v0.38.0, the pin of go-hamqtt is v0.42.0"},
		},
		{
			// HM-P3-cite-110: "at N" is not read as lines.
			"at N is no follow-on", "rows/x.yaml", "  - go-ha-catalog data/mqtt.json:6919-7163 @v0.5.0 (min_temp at 9999, max_temp :7011-7030)\n",
			[]string{"data/mqtt.json:6919-7163,7011-7030: ok"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := problems(t, e, c.file, c.src)
			for i := range got {
				got[i] = strings.Replace(got[i], ": (a module)", "", 1)
			}
			want := make([]string, len(c.want))
			for i, w := range c.want {
				want[i] = strings.Replace(w, ": a module: ", ": ", 1)
			}
			if !slices.Equal(got, want) {
				t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

// TestGeneratedTableSkipped: the table of docs/rows.md is generated from
// rows/*.yaml, which is read instead.
func TestGeneratedTableSkipped(t *testing.T) {
	src := "Prose (`cluster/onoff/gone.go:1` at v0.31.0).\n\n<!-- rows:begin (generated) -->\n| x | go-fabric cluster/onoff/gone.go:2 @v0.18.0 |\n<!-- rows:end -->\n"
	got := problems(t, fakeEnv(), "docs/rows.md", src)
	if len(got) != 1 || !strings.HasPrefix(got[0], "cluster/onoff/gone.go:1:") {
		t.Errorf("got %q, want the prose citation only", got)
	}
}

func TestChecked(t *testing.T) {
	for rel, want := range map[string]bool{
		"rows/fan.yaml": true, "plan.go": true, "rows_gen.go": false, "internal/rowfile/rowfile.go": true,
		"script/cite/main.go": true, "docs/by_design.md": true, "docs/reports/p1.md": false, "README.md": true,
		"CONCEPT.md": true, "changelog.md": false, "notes/review/x.md": false, "held/x.md": false, "go.mod": false,
	} {
		if got := checked(rel); got != want {
			t.Errorf("checked(%q) = %v, want %v", rel, got, want)
		}
	}
}

// TestRepository runs the check over this repository at go.mod's
// versions: it recognises at least the citations the phase-3 inventory
// counted (a grammar regression that drops citations turns red), and a
// moved go-fabric in go.mod (a version no citation names) turns every go-fabric citation red.
func TestRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("reads the module cache")
	}
	e, err := loadEnv(context.Background(), "../..", nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	n, problems, err := run("../..", e, true, &out)
	if err != nil {
		t.Fatal(err)
	}
	// The repository's own citations hold (HM-P3-pre-171): `go test` is
	// red on a broken citation, not only `make cite`.
	if problems > 0 {
		t.Errorf("%d citations do not hold:\n%s", problems, out.String())
	}
	// 474 citations with lines and 6 file sections in the phase-3
	// inventory (unit C's 574 counted "matter.js" itself 94 times).
	const floor = 480
	if n < floor {
		t.Errorf("%d citations recognised, the floor is %d", n, floor)
	}
	e.versions["go-fabric"] = "v0.99.0" // a version no citation names
	out.Reset()
	if _, _, err := run("../..", e, true, &out); err != nil {
		t.Fatal(err)
	}
	gf := 0
	for _, l := range strings.Split(out.String(), "\n") {
		if !strings.Contains(l, " go-fabric ") {
			continue
		}
		gf++
		if !strings.Contains(l, "PROBLEM: names ") {
			t.Errorf("holds with go.mod at v0.99.0: %s", l)
		}
	}
	if gf < 100 {
		t.Errorf("%d go-fabric citations, want at least 100", gf)
	}
}
