// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
)

// TestCatalogIsDecodedOnce: the runtime reads go-ha-catalog's tables from
// one decode per process. go-ha-catalog v0.6.0's Load* deep-copies a whole
// table per call (thousands of allocations), so a per-call load shows here.
func TestCatalogIsDecodedOnce(t *testing.T) {
	cover := &model.Basic{
		EntityKey: "c", EntityPlatform: hacatalog.PlatformCover,
		Description: model.Description{Extra: map[string]any{"supported_features": 4 | 128}},
	}
	catalogTables()
	if n := testing.AllocsPerRun(50, func() { catalogDefault("climate", "modes") }); n > 4 {
		t.Fatalf("catalogDefault: %v allocations per call", n)
	}
	if n := testing.AllocsPerRun(50, func() { features(cover) }); n > 8 {
		t.Fatalf("features: %v allocations per call", n)
	}
}

// TestCatalogDefaultStaysPristine: a caller that changes a list default
// does not change what the next call reads.
func TestCatalogDefaultStaysPristine(t *testing.T) {
	v, ok := catalogDefault("climate", "modes")
	l, isList := v.([]any)
	if !ok || !isList || len(l) == 0 {
		t.Fatalf("climate modes default %v %v", v, ok)
	}
	l[0] = "changed"
	again, _ := catalogDefault("climate", "modes")
	if again.([]any)[0] == "changed" {
		t.Fatal("the shared table changed")
	}
}

// TestCatalogDefaultMatchesTheTable: the once-built defaults answer every
// platform key as the catalog does (the key's own default, else the first
// variant's in name order), and nothing else.
func TestCatalogDefaultMatchesTheTable(t *testing.T) {
	mqtt, err := hacatalog.LoadMQTT()
	if err != nil {
		t.Fatal(err)
	}
	want := func(platform, key string) (any, bool) {
		schema := mqtt.Platforms[platform]
		if k, ok := schema.Keys[key]; ok && k.Default != nil {
			return k.Default, true
		}
		for _, name := range slices.Sorted(maps.Keys(schema.Variants)) {
			if k, ok := schema.Variants[name].Keys[key]; ok && k.Default != nil {
				return k.Default, true
			}
		}
		return nil, false
	}
	n := 0
	for platform, schema := range mqtt.Platforms {
		keys := map[string]bool{"no_such_key": true}
		for k := range schema.Keys {
			keys[k] = true
		}
		for _, v := range schema.Variants {
			for k := range v.Keys {
				keys[k] = true
			}
		}
		for key := range keys {
			wv, wok := want(platform, key)
			gv, gok := catalogDefault(platform, key)
			if wok != gok || !reflect.DeepEqual(wv, gv) {
				t.Errorf("%s.%s: got %v %v, want %v %v", platform, key, gv, gok, wv, wok)
			}
			n++
		}
	}
	if _, ok := catalogDefault("no_such_platform", "x"); ok {
		t.Error("an unknown platform has a default")
	}
	if n < 500 {
		t.Fatalf("only %d keys compared", n)
	}
}

// TestCatalogTablesLoad: catalogTables leaves a table empty when it fails
// to load (on purpose, the runtime then reads no default and no flag), so
// a broken go-ha-catalog shows here instead: both tables load and are not
// empty.
func TestCatalogTablesLoad(t *testing.T) {
	if _, err := hacatalog.LoadMQTT(); err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	if _, err := hacatalog.LoadFeatures(); err != nil {
		t.Fatalf("LoadFeatures: %v", err)
	}
	tab := catalogTables()
	if len(tab.defaults) == 0 {
		t.Fatal("no catalog defaults")
	}
	if len(tab.features) == 0 {
		t.Fatal("no feature flags")
	}
}
