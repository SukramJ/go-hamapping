// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

// Package arch holds the architecture guard of the module: go-fabric is used
// through device, contract, schema, eligibility, diagreport (the section types
// of its diagnostic reports), datatype (the typed Matter identifiers every
// facade signature names since go-fabric v0.36.0), cluster/spec (spec.Nullable,
// the type of a nullable attribute's Patch field since go-fabric v0.38.0,
// with its constructors spec.ValueOf and spec.NullOf) and the generated
// <cluster>def packages (cluster/spec/<name>) only — no node, no specserver,
// nothing below. Tests may use go-fabric's in-process test kit besides. The
// counterpart of go-fabric's script/archcheck and of go-fabric-server's
// internal/arch, as a test.
//
// Beside the facade rule, each package directory of the module has its own
// allow-list of the non-standard imports its non-test files may name
// (TestPackageImports): the runtime (the root) reads the generated table and
// never the row loader, the YAML parser or the generator.
package arch

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const goFabric = "thingfabric.dev/go-fabric/"

// facade are the go-fabric packages non-test code may import.
var facade = map[string]bool{
	"device":      true,
	"contract":    true,
	"schema":      true,
	"eligibility": true,
	"datatype":    true,
	// cluster/spec: spec.Nullable, the type of a nullable attribute's
	// Patch field in every <cluster>def package since go-fabric v0.38.0;
	// the rows set a value or a null only through it.
	"cluster/spec": true,
	// diagreport: the section types of go-fabric's diagnostic reports
	// (diagreport.Section, SectionSource, Kind), which the node facade's
	// AddDiagnosticSection takes (node.DiagnosticSectionSource aliases
	// diagreport.SectionSource) — the mapping's sections (diagnostics.go).
	"diagreport": true,
	// surface: the policies Map takes from the host, the Matter version
	// among them (device.Options.Surface), and the version the generator
	// reads go-fabric's definitions at.
	"surface": true,
}

// testOnly are the go-fabric packages a test may import besides: the
// in-process site and the node it serves, the controller's client and
// the camera kit's server types a test asserts a device's servers are
// (the scalar encoders of a write, cluster/spec, are in the facade).
var testOnly = map[string]bool{
	"fabrictest":        true,
	"node":              true,
	"controller/client": true,
	"cluster/camera":    true,
}

// notDef are the directories under go-fabric's cluster/spec that hold no
// generated <cluster>def package: the test kit (it imports im, tlv and
// testing) and test data.
var notDef = map[string]bool{
	"spectest": true,
	"testdata": true,
}

// isDef reports whether dep is a generated <cluster>def package: one
// lower-case segment (letters and digits) under cluster/spec that is not
// the test kit.
func isDef(dep string) bool {
	name, ok := strings.CutPrefix(dep, "cluster/spec/")
	if !ok || name == "" || notDef[name] {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func allowed(dep string, isTest bool) bool {
	return facade[dep] || isDef(dep) || isTest && testOnly[dep]
}

func TestImports(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	judged, err := walkImports(root, func(msg string) { t.Error(msg) })
	if err != nil {
		t.Fatal(err)
	}
	// The walk judges every go-fabric import of a non-test file; a walk that
	// sees too few has gone blind (a wrong root, a prefix that never
	// matches, every file taken for a test).
	if judged < judgedFloor {
		t.Fatalf("judged %d go-fabric imports in non-test files, want at least %d", judged, judgedFloor)
	}
}

// judgedFloor is below the count at the time of writing (more than 90:
// the root and internal/gen each import the facade and the defs they use).
const judgedFloor = 40

// walkImports applies the facade rule to every Go file under root and
// returns the number of go-fabric imports of non-test files it judged.
func walkImports(root string, report func(string)) (int, error) {
	fset := token.NewFileSet()
	judged := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		isTest := strings.HasSuffix(path, "_test.go")
		rel, _ := filepath.Rel(root, path)
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			dep, ok := strings.CutPrefix(p, goFabric)
			if !ok {
				continue
			}
			if !isTest {
				judged++
			}
			if !allowed(dep, isTest) {
				report(fmt.Sprintf("%s imports %s: below go-fabric's facade", filepath.ToSlash(rel), p))
			}
		}
		return nil
	})
	return judged, err
}

// TestImportsSeesAPlantedViolation walks a fixture with one non-test file
// importing go-fabric's node: exactly that file is reported, so the walk
// cannot go blind without turning red.
func TestImportsSeesAPlantedViolation(t *testing.T) {
	var errs []string
	judged, err := walkImports(filepath.Join("testdata", "planted"), func(msg string) { errs = append(errs, msg) })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"bad/bad.go imports thingfabric.dev/go-fabric/node: below go-fabric's facade"}
	if !slices.Equal(errs, want) || judged != 2 {
		t.Fatalf("planted walk: judged %d, errors %q; want 2, %q", judged, errs, want)
	}
}

// TestGuardRefuses holds the guard itself.
func TestGuardRefuses(t *testing.T) {
	for _, c := range []struct {
		dep  string
		test bool
	}{
		{"node", false},
		{"cluster/specserver", false},
		{"endpoint", false},
		{"bridge", false},
		{"im", false},
		{"fabrictest", false},
		{"cluster/spec/onoff/internal", false},
		{"cluster/spec/spectest", false},
		{"cluster/spec/spectest", true},
		{"cluster/spec/testdata", false},
		{"cluster/onoff", false},
		{"cluster/camera", false},
		{"controller/client", false},
		{"tlv", true},
		{"endpoint", true},
	} {
		if allowed(c.dep, c.test) {
			t.Errorf("%s (test %v) is allowed", c.dep, c.test)
		}
	}
	for _, c := range []struct {
		dep  string
		test bool
	}{
		{"device", false},
		{"contract", false},
		{"eligibility", false},
		{"schema", false},
		{"datatype", false},
		{"cluster/spec", false},
		{"diagreport", false},
		{"cluster/spec/onoff", false},
		{"fabrictest", true},
		{"node", true},
		{"cluster/camera", true},
	} {
		if !allowed(c.dep, c.test) {
			t.Errorf("%s (test %v) is refused", c.dep, c.test)
		}
	}
}

const self = "sukramj.dev/go-hamapping/"

// facadeOrDef is the facade rule for non-test code.
func facadeOrDef(p string) bool {
	dep, ok := strings.CutPrefix(p, goFabric)
	return ok && allowed(dep, false)
}

// deviceOrDef is internal/gen's part of the facade: the generator reads the
// device kit's tables and the generated definitions of one Matter version
// (surface, schema), and names their typed identifiers (datatype), nothing
// else.
func deviceOrDef(p string) bool {
	dep, ok := strings.CutPrefix(p, goFabric)
	return ok && (slices.Contains([]string{"device", "datatype", "schema", "surface"}, dep) || isDef(dep))
}

func oneOf(names ...string) func(string) bool {
	return func(p string) bool { return slices.Contains(names, p) }
}

func anyOf(rules ...func(string) bool) func(string) bool {
	return func(p string) bool {
		return slices.ContainsFunc(rules, func(r func(string) bool) bool { return r(p) })
	}
}

// packageImports is the allow-list of non-standard imports of each package
// directory's non-test files (taken from `go list` at the time of writing).
// A directory with Go files and no entry is red, and so is an entry whose
// directory has none: a new package is a reviewed decision. Test files are
// judged by the facade rule only (TestImports).
var packageImports = map[string]func(string) bool{
	// The runtime: the generated table, the catalog, go-hamqtt's model and
	// go-fabric's facade. Never the row loader, the YAML parser or the
	// generator: rows are build-time data.
	".":                 anyOf(oneOf("sukramj.dev/go-ha-catalog", "sukramj.dev/go-hamqtt/model"), facadeOrDef),
	"internal/gen":      anyOf(oneOf(self+"internal/rowfile", "sukramj.dev/go-ha-catalog"), deviceOrDef),
	"internal/gen/cmd":  oneOf(self+"internal/gen", self+"internal/rowfile"),
	"internal/rowfile":  oneOf("gopkg.in/yaml.v3", "sukramj.dev/go-ha-catalog"),
	"internal/arch":     oneOf(),
	"script/coverfloor": oneOf(),
	// The citation guard: the standard library only (its test may import
	// golang.org/x/mod/zip; test imports are judged apart).
	"script/cite": oneOf(),
	// The guard of the heads: tests only.
	"script/headercheck": oneOf(),
}

// isStd reports whether p is a standard-library import path: no dot in its
// first element.
func isStd(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return !strings.Contains(first, ".")
}

// packageImportErrors applies packageImports to the module under root.
func packageImportErrors(root string, allow map[string]func(string) bool) ([]string, error) {
	var errs []string
	seen := map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		dir := filepath.ToSlash(rel)
		rule, ok := allow[dir]
		if !ok {
			if !seen[dir] {
				errs = append(errs, fmt.Sprintf("%s: a package directory without an entry in packageImports", dir))
			}
			seen[dir] = true
			return nil
		}
		seen[dir] = true
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !isStd(p) && !rule(p) {
				errs = append(errs, fmt.Sprintf("%s imports %s: not in its package's allow-list", filepath.ToSlash(filepath.Join(rel, filepath.Base(path))), p))
			}
		}
		return nil
	})
	for dir := range allow {
		if !seen[dir] {
			errs = append(errs, fmt.Sprintf("%s: a stale entry in packageImports (no Go file there)", dir))
		}
	}
	slices.Sort(errs)
	return errs, err
}

func TestPackageImports(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	errs, err := packageImportErrors(root, packageImports)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range errs {
		t.Error(e)
	}
}

// TestPackageGuardRefuses holds the per-package allow-list itself.
func TestPackageGuardRefuses(t *testing.T) {
	for _, c := range []struct{ dir, imp string }{
		{".", self + "internal/rowfile"},
		{".", self + "internal/gen"},
		{".", "gopkg.in/yaml.v3"},
		{".", goFabric + "node"},
		{".", goFabric + "cluster/spec/spectest"},
		{".", "sukramj.dev/go-hamqtt/discovery"},
		{"internal/gen", goFabric + "contract"},
		{"internal/gen", "gopkg.in/yaml.v3"},
		{"internal/gen/cmd", "sukramj.dev/go-ha-catalog"},
		{"internal/rowfile", self + "internal/gen"},
		{"script/coverfloor", "golang.org/x/mod/zip"},
		{"script/cite", "golang.org/x/mod/zip"},
	} {
		if packageImports[c.dir](c.imp) {
			t.Errorf("%s may import %s", c.dir, c.imp)
		}
	}
	for _, c := range []struct{ dir, imp string }{
		{".", "sukramj.dev/go-ha-catalog"},
		{".", "sukramj.dev/go-hamqtt/model"},
		{".", goFabric + "device"},
		{".", goFabric + "cluster/spec/onoff"},
		{"internal/gen", self + "internal/rowfile"},
		{"internal/gen", goFabric + "device"},
		{"internal/gen/cmd", self + "internal/gen"},
		{"internal/rowfile", "gopkg.in/yaml.v3"},
	} {
		if !packageImports[c.dir](c.imp) {
			t.Errorf("%s may not import %s", c.dir, c.imp)
		}
	}
}

// TestPackageGuardSeesNewAndStale walks the planted fixture with an allow-list
// that names one of its directories and one that does not exist.
func TestPackageGuardSeesNewAndStale(t *testing.T) {
	errs, err := packageImportErrors(filepath.Join("testdata", "planted"), map[string]func(string) bool{
		"good":  oneOf(),
		"stale": oneOf(),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"bad: a package directory without an entry in packageImports",
		"good/good.go imports thingfabric.dev/go-fabric/device: not in its package's allow-list",
		"stale: a stale entry in packageImports (no Go file there)",
	}
	if !slices.Equal(errs, want) {
		t.Fatalf("errors %q, want %q", errs, want)
	}
}
