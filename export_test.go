// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import "slices"

// The row table for the external tests (package hamapping_test). This file
// is compiled into tests only: the row tree is not part of the package's
// API (decision 112).

// Rows returns the table, in the order Map tries it: the slice is a copy,
// the rows' clusters, predicates and maps are shared and read-only.
func Rows() []rowSpec { return slices.Clone(rows) }

type (
	Row         = rowSpec
	Cluster     = clusterSpec
	Linear      = linearSpec
	Measurement = measurementSpec
	When        = whenSpec
)
