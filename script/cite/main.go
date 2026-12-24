// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

// Structure: parallel to script/cite/main.go (go-ha2fabric) — both check that a citation names the version of go.mod and that its file and lines exist there.

// The tool began in go-ha2fabric (script/cite at c3a9770), of the same owner,
// and has changed here since.

// Command cite checks the repository's citations.
//
// Usage: go run ./script/cite [-list] [-core DIR] [-matterjs DIR] [-hub DIR] [-chip DIR]
//
// Offline, as `make ci` runs it:
//
//   - a citation of go-fabric, go-ha-catalog or go-hamqtt names go.mod's
//     version of that module, the file exists in the module cache at that
//     version (go mod download -json) and every range lies inside it — a
//     bump of go.mod fails here until every citation is read again and
//     re-pinned;
//   - a citation of home-assistant/core, matter.js,
//     home-assistant-matter-hub or connectedhomeip names that reference's
//     one pin: 2026.12.2, 862ad75f, 664575a, 6170af84;
//   - a citation of this repository (a path the working tree has, cited
//     with lines and without a pin of its own) has every range inside the
//     file as it is now.
//
// With -core (the directory holding a core export's homeassistant/) and
// -matterjs, -hub, -chip (git clones, read at the pin with git ls-tree and
// git show), the file and every range of those references' citations are
// checked too (`make cite-check`, local only).
//
// Red: a citation without a pin, a path that does not resolve, a range
// outside its file, a pin other than the one allowed.
//
// The files read: rows/*.yaml, the root's *.go but rows_gen.go,
// internal/** and script/** (*.go, *.md), docs/*.md without the generated
// table of docs/rows.md (rows/*.yaml is its source), README.md,
// CONCEPT.md, CLAUDE.md and SECURITY.md. History keeps the pins it was
// written at and is not read: changelog.md, held/.
//
// The forms it reads, and no others:
//
//   - A block is a YAML line, a run of YAML comment lines, a Go comment
//     group, or a Markdown paragraph, list item, table row or heading;
//     its lines are joined, so a citation may wrap.
//   - A citation is a path with a file extension and lines,
//     "path:a-b, c, d-e", or a path followed directly by its pin (a
//     section of a file: the file is checked, not the lines).
//   - Its pin is "@X" or "at X" (X in backticks or not) after it in the
//     block: the first one before the next path, else the first one
//     after it (one pin after a list of paths pins each). A pin standing
//     before the path does not count.
//   - A follow-on ":a-b" after a separator (a space, comma, "(", ";")
//     cites the last path before it again. "at N" is not read as lines:
//     write ":N".
//   - A path without a directory resolves as the path of the same name
//     earlier in the block, else as the one file of the reference whose
//     path ends with it; a path with a directory resolves as it is, else
//     as such a suffix (core: under homeassistant/components/ or
//     homeassistant/ too).
//   - The reference is the pin's: a calendar version is core; a commit is
//     the reference whose pin it is, else the one the block names last
//     before the path ("matter.js", "matter-hub", "connectedhomeip"); a
//     vX.Y.Z is the module the block names last before the path
//     ("go-fabric", "go-ha-catalog", "go-hamqtt"), else the one module
//     the path resolves in.
//
// -list prints every citation it recognised, with its result.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// A reference is one cited source.
type reference struct {
	name     string   // as the output names it
	mentions []string // the words that name it in a block
	module   string   // the module path of a module reference
	pin      string   // the one allowed pin of an exported reference
	prefixes []string // directories a path may leave out
}

// references, the modules first.
var references = []reference{
	{name: "go-fabric", mentions: []string{"go-fabric"}, module: "thingfabric.dev/go-fabric"},
	{name: "go-ha-catalog", mentions: []string{"go-ha-catalog"}, module: "sukramj.dev/go-ha-catalog"},
	{name: "go-hamqtt", mentions: []string{"go-hamqtt"}, module: "sukramj.dev/go-hamqtt"},
	{name: "home-assistant/core", mentions: []string{"home-assistant/core"}, pin: "2026.12.2", prefixes: []string{"homeassistant/components/", "homeassistant/"}},
	{name: "matter.js", mentions: []string{"matter.js"}, pin: "862ad75f"},
	{name: "home-assistant-matter-hub", mentions: []string{"home-assistant-matter-hub", "matter-hub"}, pin: "664575a"},
	{name: "connectedhomeip", mentions: []string{"connectedhomeip"}, pin: "6170af84"},
}

func refByName(name string) *reference {
	for i := range references {
		if references[i].name == name {
			return &references[i]
		}
	}
	return nil
}

// A tree is a reference's files at its pin, or this repository's.
type tree interface {
	files() []string // sorted slash paths
	lines(path string) (int, error)
}

// dirTree is a directory: a module in the cache, an export, the working
// tree.
type dirTree struct {
	dir   string
	list  []string
	count map[string]int
}

func newDirTree(dir string) (*dirTree, error) {
	var list []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Dot directories, and the git-excluded held/ of a review
			// worktree: a local run resolves against what a CI checkout
			// has.
			if p != dir && (strings.HasPrefix(d.Name(), ".") || p == filepath.Join(dir, "held")) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		list = append(list, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(list)
	return &dirTree{dir: dir, list: list, count: map[string]int{}}, err
}

func (t *dirTree) files() []string { return t.list }

func (t *dirTree) lines(p string) (int, error) {
	if n, ok := t.count[p]; ok {
		return n, nil
	}
	b, err := os.ReadFile(filepath.Join(t.dir, filepath.FromSlash(p))) //nolint:gosec // a file the tree listed
	if err != nil {
		return 0, err
	}
	n := countLines(b)
	t.count[p] = n
	return n, nil
}

// gitTree is a clone read at a commit.
type gitTree struct {
	dir, pin string
	list     []string
	count    map[string]int
}

func newGitTree(ctx context.Context, dir, pin string) (*gitTree, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "ls-tree", "-r", "--name-only", pin).Output() //nolint:gosec // the clone and pin the caller names
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s in %s: %w", pin, dir, err)
	}
	list := strings.Split(strings.TrimSpace(string(out)), "\n")
	sort.Strings(list)
	return &gitTree{dir: dir, pin: pin, list: list, count: map[string]int{}}, nil
}

func (t *gitTree) files() []string { return t.list }

func (t *gitTree) lines(p string) (int, error) {
	if n, ok := t.count[p]; ok {
		return n, nil
	}
	b, err := exec.Command("git", "-C", t.dir, "show", t.pin+":"+p).Output() //nolint:gosec,noctx // a path ls-tree listed
	if err != nil {
		return 0, fmt.Errorf("git show %s:%s: %w", t.pin, p, err)
	}
	n := countLines(b)
	t.count[p] = n
	return n, nil
}

func countLines(b []byte) int {
	n := bytes.Count(b, []byte("\n"))
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return n
}

// resolve finds p in t: as it is, under one of prefixes, or as the one
// file whose path ends with "/"+p.
func resolve(t tree, p string, prefixes []string) (string, bool) {
	files := t.files()
	for _, pre := range append([]string{""}, prefixes...) {
		if _, ok := slices.BinarySearch(files, pre+p); ok {
			return pre + p, true
		}
	}
	hit := ""
	for _, f := range files {
		if strings.HasSuffix(f, "/"+p) {
			if hit != "" {
				return "", false
			}
			hit = f
		}
	}
	return hit, hit != ""
}

// env is what a run checks against.
type env struct {
	versions map[string]string // module reference -> go.mod's version
	trees    map[string]tree   // reference -> its tree; "" is this repository
}

// span is a cited line range.
type span struct{ from, to int }

// citation is one recognised citation.
type citation struct {
	file  string
	line  int
	own   bool   // a file of this repository
	ref   string // "" for a version no module was named for
	path  string // as resolved against the block (an earlier full path)
	spans []span
	pin   string
}

// line is one line of a block.
type line struct {
	n    int
	text string
}

var (
	pathRe = regexp.MustCompile(`((?:[A-Za-z0-9_.\-]+/)*[A-Za-z0-9_\-][A-Za-z0-9_.\-]*\.(?:go|md|yaml|yml|json|txt|ts|js|mjs|py|xml|h|cpp|c|toml))\b`)
	pinRe  = regexp.MustCompile("(?:@|\\bat)\\s*`?(v\\d+\\.\\d+\\.\\d+|\\d{4}\\.\\d+\\.\\d+|[0-9a-f]{7,40})\\b`?")
	// followRe is a follow-on ":12-34" after a separator.
	followRe = regexp.MustCompile("(?:^|[\\s,(;`])(:\\s?\\d+(?:-\\d+)?)")
	calRe    = regexp.MustCompile(`^\d{4}\.\d+\.\d+$`)
	itemRe   = regexp.MustCompile(`^\s*(?:[-*+]|\d+\.)\s`)
)

// isPin tells a pin from a number: a commit has a letter.
func isPin(s string) bool {
	return strings.HasPrefix(s, "v") || strings.Contains(s, ".") || strings.ContainsAny(s, "abcdef")
}

func main() {
	list := flag.Bool("list", false, "print every recognised citation")
	core := flag.String("core", "", "directory holding a home-assistant/core export's homeassistant/ (local check)")
	matterjs := flag.String("matterjs", "", "matter.js clone (local check)")
	hub := flag.String("hub", "", "home-assistant-matter-hub clone (local check)")
	chip := flag.String("chip", "", "connectedhomeip clone (local check)")
	flag.Parse()
	ctx := context.Background()
	e, err := loadEnv(ctx, ".", map[string]string{
		"home-assistant/core": *core, "matter.js": *matterjs, "home-assistant-matter-hub": *hub, "connectedhomeip": *chip,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "cite:", err)
		os.Exit(2)
	}
	n, problems, err := run(".", e, *list, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cite:", err)
		os.Exit(2)
	}
	if problems > 0 {
		fmt.Printf("cite: %d of %d citations do not hold\n", problems, n)
		os.Exit(1)
	}
	fmt.Printf("cite: %d citations hold\n", n)
}

// loadEnv reads go.mod's version and the module cache's tree of each
// module reference, the working tree, and the exported references the
// caller gives a directory for.
func loadEnv(ctx context.Context, root string, exported map[string]string) (*env, error) {
	e := &env{versions: map[string]string{}, trees: map[string]tree{}}
	args := []string{"mod", "download", "-json"}
	for _, r := range references {
		if r.module != "" {
			args = append(args, r.module)
		}
	}
	cmd := exec.CommandContext(ctx, "go", args...) //nolint:gosec // fixed arguments
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("go mod download: %w: %s", err, ee.Stderr)
		}
		return nil, fmt.Errorf("go mod download: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var m struct{ Path, Version, Dir, Error string }
		if err := dec.Decode(&m); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if m.Error != "" {
			return nil, fmt.Errorf("%s: %s", m.Path, m.Error)
		}
		for _, r := range references {
			if r.module != m.Path {
				continue
			}
			t, err := newDirTree(m.Dir)
			if err != nil {
				return nil, err
			}
			e.versions[r.name], e.trees[r.name] = m.Version, t
		}
	}
	for _, r := range references {
		if r.module != "" && e.trees[r.name] == nil {
			return nil, fmt.Errorf("%s is not in go.mod", r.module)
		}
	}
	own, err := newDirTree(root)
	if err != nil {
		return nil, err
	}
	e.trees[""] = own
	for name, dir := range exported {
		if dir == "" {
			continue
		}
		r := refByName(name)
		var t tree
		if r.name == "home-assistant/core" {
			t, err = newDirTree(dir)
		} else {
			t, err = newGitTree(ctx, dir, r.pin)
		}
		if err != nil {
			return nil, err
		}
		e.trees[name] = t
	}
	return e, nil
}

// history is what keeps the pins it was written at.
var history = []string{"held", "changelog.md"}

// checked reports whether the file at the slash path rel is read.
func checked(rel string) bool {
	dir, base := filepath.Split(rel)
	dir = strings.TrimSuffix(dir, "/")
	switch {
	case slices.ContainsFunc(history, func(h string) bool { return rel == h || strings.HasPrefix(rel, h+"/") }):
		return false
	case dir == "" && strings.HasSuffix(base, ".go"):
		return base != "rows_gen.go"
	case dir == "":
		return slices.Contains([]string{"README.md", "CONCEPT.md", "CLAUDE.md", "SECURITY.md"}, base)
	case dir == "rows":
		return strings.HasSuffix(base, ".yaml")
	case dir == "docs":
		return strings.HasSuffix(base, ".md")
	case strings.HasPrefix(rel, "internal/"), strings.HasPrefix(rel, "script/"):
		return strings.HasSuffix(base, ".go") || strings.HasSuffix(base, ".md")
	}
	return false
}

// run checks every citation under root and writes the problems, or with
// list every citation, to w.
func run(root string, e *env, list bool, w io.Writer) (n, problems int, err error) {
	own := e.trees[""]
	for _, rel := range own.files() {
		if !checked(rel) {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // a file of the working tree
		if err != nil {
			return n, problems, err
		}
		blocks, err := fileBlocks(rel, src)
		if err != nil {
			return n, problems, err
		}
		for _, b := range blocks {
			for _, c := range cites(rel, b, e) {
				n++
				p := check(c, e)
				if p != "" {
					problems++
				}
				switch {
				case list:
					_, _ = fmt.Fprintf(w, "%s:%d: %s %s%s %s: %s\n", c.file, c.line, refName(c), c.path, colonSpans(c.spans), orNone(c.pin), orOK(p))
				case p != "":
					_, _ = fmt.Fprintf(w, "%s:%d: %s %s%s: %s\n", c.file, c.line, refName(c), c.path, colonSpans(c.spans), p)
				}
			}
		}
	}
	return n, problems, nil
}

func refName(c citation) string {
	switch {
	case c.own:
		return "(this repository)"
	case c.ref == "":
		return "(a module)"
	}
	return c.ref
}

func orNone(v string) string {
	if v == "" {
		return "(no pin)"
	}
	return v
}

func orOK(p string) string {
	if p == "" {
		return "ok"
	}
	return "PROBLEM: " + p
}

// fileBlocks splits a file into its blocks.
func fileBlocks(name string, src []byte) ([][]line, error) {
	switch {
	case strings.HasSuffix(name, ".go"):
		return goBlocks(name, src)
	case strings.HasSuffix(name, ".yaml"):
		return yamlBlocks(string(src)), nil
	}
	return textBlocks(string(src), name == "docs/rows.md"), nil
}

func goBlocks(name string, src []byte) ([][]line, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	out := make([][]line, 0, len(f.Comments))
	for _, g := range f.Comments {
		var b []line
		for _, c := range g.List {
			n := fset.Position(c.Slash).Line
			if text, ok := strings.CutPrefix(c.Text, "/*"); ok {
				for i, l := range strings.Split(strings.TrimSuffix(text, "*/"), "\n") {
					b = append(b, line{n + i, l})
				}
				continue
			}
			b = append(b, line{n, strings.TrimPrefix(c.Text, "//")})
		}
		out = append(out, b)
	}
	return out, nil
}

// yamlBlocks: a run of comment lines is one block, every other line its
// own.
func yamlBlocks(src string) [][]line {
	var out [][]line
	var cur []line
	flush := func() {
		if len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
	}
	for i, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if c, ok := strings.CutPrefix(t, "#"); ok {
			cur = append(cur, line{i + 1, c})
			continue
		}
		flush()
		if t != "" {
			out = append(out, []line{{i + 1, l}})
		}
	}
	flush()
	return out
}

// The generated table of docs/rows.md lies between these markers.
const (
	tableBegin = "<!-- rows:begin"
	tableEnd   = "<!-- rows:end"
)

func textBlocks(src string, skipTable bool) [][]line {
	var out [][]line
	var cur []line
	flush := func() {
		if len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
	}
	inTable := false
	for i, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case skipTable && strings.HasPrefix(t, tableBegin):
			flush()
			inTable = true
		case skipTable && strings.HasPrefix(t, tableEnd):
			inTable = false
		case inTable:
		case t == "":
			flush()
		case strings.HasPrefix(t, "|") || strings.HasPrefix(t, "#"):
			flush()
			out = append(out, []line{{i + 1, l}})
		case itemRe.MatchString(l):
			flush()
			cur = append(cur, line{i + 1, l})
		default:
			cur = append(cur, line{i + 1, l})
		}
	}
	flush()
	return out
}

// cites are the citations of one block.
func cites(file string, b []line, e *env) []citation {
	var text strings.Builder
	starts := make([]int, 0, len(b))
	for _, l := range b {
		starts = append(starts, text.Len())
		text.WriteString(l.text)
		text.WriteByte(' ')
	}
	s := text.String()
	lineAt := func(off int) int {
		i := sort.SearchInts(starts, off+1) - 1
		return b[max(i, 0)].n
	}
	paths := pathRe.FindAllStringSubmatchIndex(s, -1)
	pins := pinRe.FindAllStringSubmatchIndex(s, -1)
	var out []citation
	for i, m := range paths {
		p := s[m[2]:m[3]]
		if !strings.Contains(p, "/") {
			// A bare name: the path of the same name earlier in the block.
			for j := i - 1; j >= 0; j-- {
				if q := s[paths[j][2]:paths[j][3]]; strings.HasSuffix(q, "/"+p) {
					p = q
					break
				}
			}
		}
		end := len(s)
		if i+1 < len(paths) {
			end = paths[i+1][0]
		}
		spans, read := readSpans(s[m[1]:end])
		after := m[1] + read
		for _, f := range followRe.FindAllStringSubmatchIndex(s[after:end], -1) {
			sp, _ := readSpans(s[after+f[2] : end])
			spans = append(spans, sp...)
		}
		pin, attached := "", false
		for _, pm := range pins {
			if pm[0] < m[1] || !isPin(s[pm[2]:pm[3]]) {
				continue
			}
			pin, attached = s[pm[2]:pm[3]], pm[0] < end
			break
		}
		_, local := resolve(e.trees[""], p, nil)
		c := citation{file: file, line: lineAt(m[0]), path: p, spans: spans}
		switch {
		case len(spans) == 0 && !attached:
			continue // a path named, not cited
		case local && !attached:
			c.own = true
			out = append(out, c)
			continue
		case pin == "":
			c.ref = mentioned(s[:m[0]], false)
			if c.ref == "" {
				c.ref = "?"
			}
			out = append(out, c)
			continue
		}
		c.pin = pin
		c.ref = pinRef(pin, s[:m[0]])
		if r := refByName(c.ref); r != nil && r.module != "" {
			if _, ok := resolve(e.trees[c.ref], p, nil); !ok && local {
				if len(spans) == 0 {
					continue // this repository's file, named with its own version
				}
				c.own, c.ref, c.pin = true, "", ""
			}
		}
		out = append(out, c)
	}
	return out
}

// mentioned is the reference the text names last; modules only, or the
// exported references only.
func mentioned(before string, exported bool) string {
	best, at := "", -1
	for _, r := range references {
		if exported != (r.module == "") {
			continue
		}
		for _, w := range r.mentions {
			if i := strings.LastIndex(before, w); i > at {
				best, at = r.name, i
			}
		}
	}
	return best
}

// pinRef is the reference a pin names, the block's text before the path
// deciding where the pin does not.
func pinRef(pin, before string) string {
	switch {
	case calRe.MatchString(pin):
		return "home-assistant/core"
	case strings.HasPrefix(pin, "v"):
		return mentioned(before, false) // "" leaves it to check: the module the path resolves in
	}
	for _, r := range references {
		if r.pin == pin {
			return r.name
		}
	}
	if r := mentioned(before, true); r != "" {
		return r
	}
	return "?"
}

// check says what is wrong with c, or "".
func check(c citation, e *env) string {
	if c.own {
		return checkRanges(e.trees[""], c.path, c.spans, nil, "the working tree")
	}
	if c.pin == "" {
		return "names no pin"
	}
	if c.ref == "" {
		// A version and no module named: the one module the path is in.
		var hits []string
		for _, r := range references {
			if r.module != "" {
				if _, ok := resolve(e.trees[r.name], c.path, nil); ok {
					hits = append(hits, r.name)
				}
			}
		}
		if len(hits) != 1 {
			return fmt.Sprintf("%s: no module named before it, and %d of go-fabric, go-ha-catalog and go-hamqtt have the path", c.pin, len(hits))
		}
		c.ref = hits[0]
	}
	r := refByName(c.ref)
	if r == nil {
		return "pin " + c.pin + " is no reference's"
	}
	var problems []string
	want := r.pin
	if r.module != "" {
		want = e.versions[r.name]
	}
	if c.pin != want {
		problems = append(problems, fmt.Sprintf("names %s, the pin of %s is %s", c.pin, r.name, want))
	}
	if t := e.trees[r.name]; t != nil {
		if p := checkRanges(t, c.path, c.spans, r.prefixes, r.name+" at "+want); p != "" {
			problems = append(problems, p)
		}
	}
	return strings.Join(problems, "; ")
}

// checkRanges says whether path resolves in t and every span lies inside it.
func checkRanges(t tree, path string, spans []span, prefixes []string, where string) string {
	full, ok := resolve(t, path, prefixes)
	if !ok {
		return "not one file in " + where
	}
	if len(spans) == 0 {
		return ""
	}
	n, err := t.lines(full)
	if err != nil {
		return err.Error()
	}
	var problems []string
	for _, sp := range spans {
		if sp.from < 1 || sp.to < sp.from || sp.to > n {
			problems = append(problems, fmt.Sprintf("lines %d-%d are not in %s (%d lines) in %s", sp.from, sp.to, full, n, where))
		}
	}
	return strings.Join(problems, "; ")
}

// readSpans reads ":12-34, 56" at the start of s (after backticks or
// quotes) and returns the spans and how far it read; a number followed by
// "." and a digit is a version, not a line.
func readSpans(s string) (spans []span, read int) {
	i := 0
	for i < len(s) && (s[i] == '`' || s[i] == '"') {
		i++
	}
	if i >= len(s) || s[i] != ':' {
		return nil, 0
	}
	i++
	for {
		for i < len(s) && (s[i] == ' ' || s[i] == '`') {
			i++
		}
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i {
			break
		}
		from, _ := strconv.Atoi(s[i:j])
		to, k := from, j
		if k+1 < len(s) && s[k] == '-' && s[k+1] >= '0' && s[k+1] <= '9' {
			k++
			e := k
			for e < len(s) && s[e] >= '0' && s[e] <= '9' {
				e++
			}
			to, _ = strconv.Atoi(s[k:e])
			k = e
		}
		if k+1 < len(s) && s[k] == '.' && s[k+1] >= '0' && s[k+1] <= '9' {
			break
		}
		spans = append(spans, span{from, to})
		i, read = k, k
		if i < len(s) && s[i] == ',' {
			n := i + 1
			for n < len(s) && s[n] == ' ' {
				n++
			}
			if n < len(s) && s[n] >= '0' && s[n] <= '9' {
				i = n
				continue
			}
		}
		break
	}
	return spans, read
}

func colonSpans(sp []span) string {
	if len(sp) == 0 {
		return ""
	}
	parts := make([]string, 0, len(sp))
	for _, s := range sp {
		if s.from == s.to {
			parts = append(parts, strconv.Itoa(s.from))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", s.from, s.to))
		}
	}
	return ":" + strings.Join(parts, ",")
}
