// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

// Command coverfloor checks the statement coverage of each package
// against its floor. It reads a profile of
// `go test -coverpkg=./... -coverprofile=FILE ./...` — every test binary's
// blocks, a block covered when any binary covered it — and floors.txt
// beside this file, one line per key (# comments):
//
//	<package> <percent>          the floor of a package directory
//	<./file.go> <percent>        a file counted under its own key, apart
//	                             from its package (a generated file)
//	<package> exclude <reason>   a package the check does not hold
//
// Every package in the profile needs a line, and every line a package or
// file in the profile; a key named twice is refused.
//
// Usage: go run ./script/coverfloor FILE
//
// The floors are a ratchet: raise one in the commit that raises the
// coverage, never lower one without a reason in that commit.
//
// The tool began in go-fabric-server (script/coverfloor) and has changed
// here since.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

const module = "sukramj.dev/go-hamapping/"

type block struct {
	stmts   int
	covered bool
}

// floor is one line of the floors file.
type floor struct {
	pct     float64
	exclude string // the reason, when the key is excluded
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: coverfloor PROFILE")
		os.Exit(2)
	}
	os.Exit(run(os.Args[1], "script/coverfloor/floors.txt", os.Stdout, os.Stderr))
}

// run checks the profile against the floors and returns the exit code:
// 0 when every key holds, 1 when one does not, 2 on an input error.
func run(profile, floorsFile string, stdout, stderr io.Writer) int {
	blocks, err := readProfile(profile)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "coverfloor:", err)
		return 2
	}
	floors, err := readFloors(floorsFile)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "coverfloor:", err)
		return 2
	}
	total, covered := map[string]int{}, map[string]int{}
	pkgs := map[string]bool{}
	for key, b := range blocks {
		file := strings.TrimPrefix(key[:strings.IndexByte(key, ':')], module)
		pkg := path.Dir(file)
		pkgs[pkg] = true
		k := pkg
		if _, ok := floors[fileKey(file)]; ok {
			k = fileKey(file)
		}
		total[k] += b.stmts
		if b.covered {
			covered[k] += b.stmts
		}
	}
	keys := make([]string, 0, len(total))
	for k := range total {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	failed := false
	for _, k := range keys {
		pct := 100 * float64(covered[k]) / float64(max(total[k], 1))
		f, ok := floors[k]
		switch {
		case !ok:
			_, _ = fmt.Fprintf(stdout, "✗ %-28s %6.1f%%  no floor line (a floor or `exclude <reason>`)\n", k, pct)
			failed = true
		case f.exclude != "":
			_, _ = fmt.Fprintf(stdout, "  %-28s %6.1f%%  excluded: %s\n", k, pct, f.exclude)
		default:
			mark := "  "
			if pct+1e-9 < f.pct {
				mark, failed = "✗ ", true
			}
			_, _ = fmt.Fprintf(stdout, "%s%-28s %6.1f%%  floor %5.1f%%\n", mark, k, pct, f.pct)
		}
	}
	for k := range floors {
		_, isKey := total[k]
		if !isKey && !pkgs[k] {
			_, _ = fmt.Fprintf(stdout, "✗ %-28s has a floor line but no statements in the profile\n", k)
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

// fileKey is the floors key of a file: its path from the module root with
// a leading "./" (rows_gen.go → ./rows_gen.go).
func fileKey(file string) string {
	return "./" + file
}

func readProfile(name string) (map[string]block, error) {
	f, err := os.Open(name) //nolint:gosec // the profile the caller names
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	blocks := map[string]block{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		// file:a.b,c.d stmts count
		fields := strings.Fields(line)
		if len(fields) != 3 || !strings.Contains(fields[0], ":") {
			return nil, fmt.Errorf("profile line %q", line)
		}
		stmts, err1 := strconv.Atoi(fields[1])
		count, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("profile line %q", line)
		}
		b := blocks[fields[0]]
		b.stmts = stmts
		b.covered = b.covered || count > 0
		blocks[fields[0]] = b
	}
	return blocks, sc.Err()
}

func readFloors(name string) (map[string]floor, error) {
	b, err := os.ReadFile(name) //nolint:gosec // the repository's floors file
	if err != nil {
		return nil, err
	}
	out := map[string]floor{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		var f floor
		switch {
		case len(fields) >= 3 && fields[1] == "exclude":
			f.exclude = strings.Join(fields[2:], " ")
		case len(fields) == 2:
			v, err := strconv.ParseFloat(fields[1], 64)
			if err != nil || v < 0 || v > 100 {
				return nil, fmt.Errorf("floors line %q", line)
			}
			f.pct = v
		default:
			return nil, fmt.Errorf("floors line %q", line)
		}
		if _, dup := out[fields[0]]; dup {
			return nil, fmt.Errorf("floors line %q: %s is named twice", line, fields[0])
		}
		out[fields[0]] = f
	}
	return out, nil
}
