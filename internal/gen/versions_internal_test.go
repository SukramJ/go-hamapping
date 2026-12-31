// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"bytes"
	"testing"

	"thingfabric.dev/go-fabric/surface"

	"sukramj.dev/go-hamapping/internal/rowfile"
)

// tableDefs are the cluster packages at the version the table is written
// against.
func tableDefs(tb testing.TB) map[string]def {
	tb.Helper()
	p, err := tableVersion.Profile()
	if err != nil {
		tb.Fatal(err)
	}
	return defsAt(p)
}

// TestTableIsTheSameAtEveryVersion: the generated rows hold facts of
// go-fabric's definitions (bounds, nullability, command presence), read at
// tableVersion, while the version served is the host's. Read at any version
// go-fabric serves, the rows come out the same.
func TestTableIsTheSameAtEveryVersion(t *testing.T) {
	files, err := rowfile.Load("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	want, err := GenerateFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range surface.Versions() {
		got, err := generateAt(v.Version, files)
		if err != nil {
			t.Errorf("Matter %s: %v", v.Version, err)
		} else if !bytes.Equal(got, want) {
			t.Errorf("Matter %s: other rows than at %s", v.Version, tableVersion)
		}
	}
	if _, err := generateAt("", files); err == nil {
		t.Error("generated without a version")
	}
}
