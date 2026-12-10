// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"sync"

	"thingfabric.dev/go-fabric/contract"
)

// measure is the measurement source a row declares (device.Measurement):
// a riding row's on its primary, the kit serving the battery's as
// PowerSource with BatPercentRemaining from the percentage — the form
// go-fabric's cookbook gives for a battery beside a measurement
// (docs/guides/embed-in-a-daemon.md section 3, v0.11.0) — and a
// Measurement row's on its own endpoint, the kit serving a CO2, PM2.5 or
// PM10 source as go-fabric's concentration server and the AirQuality
// server that grades its reading (go-fabric device/measurement.go:16-31,49-53 @v0.37.0;
// go-fabric cluster/measurement/materializers.go:69-91,156-176 @v0.37.0).
type measure struct {
	class contract.MeasurementClass
	// grades are the AirQuality grades a concentration source selects.
	grades contract.AirQualityLevels

	mu       sync.Mutex
	value    float64
	observed bool
	next     int
	notify   map[int]func()
}

var (
	_ contract.MeasurementSource            = (*measure)(nil)
	_ contract.ChangeNotifier               = (*measure)(nil)
	_ contract.ConcentrationSelectionSource = (*measure)(nil)
)

func (m *measure) MatterMeasurementClass() contract.MeasurementClass { return m.class }

// MatterConcentrationSelection implements
// contract.ConcentrationSelectionSource: the numeric reading alone, and
// the AirQuality grades of the row (go-fabric contract/matter.go:739-743,757-777 @v0.37.0); go-fabric's AirQuality server beside a
// CO2, PM2.5 or PM10 concentration grades the reading on its pollutant
// bands into them, folding a grade not selected towards Poor
// (go-fabric cluster/measurement/measurement.go:1342-1357,1376-1384 @v0.37.0;
// go-fabric cluster/measurement/concentration_selection.go:169-218,220-245 @v0.37.0).
// A battery source has no concentration server that asks.
func (m *measure) MatterConcentrationSelection() contract.ConcentrationSelection {
	return contract.ConcentrationSelection{AirQuality: m.grades}
}

func (m *measure) MatterFloatValue() (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.value, m.observed
}

func (m *measure) OnMatterValueChanged(cb func()) (unsubscribe func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.notify == nil {
		m.notify = map[int]func(){}
	}
	id := m.next
	m.next++
	m.notify[id] = cb
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			delete(m.notify, id)
			m.mu.Unlock()
		})
	}
}

// set stores a value (observed false: unknown) and notifies a change.
func (m *measure) set(value float64, observed bool) bool {
	m.mu.Lock()
	if m.observed == observed && m.value == value {
		m.mu.Unlock()
		return false
	}
	m.value, m.observed = value, observed
	cbs := make([]func(), 0, len(m.notify))
	for _, cb := range m.notify {
		cbs = append(cbs, cb)
	}
	m.mu.Unlock()
	for _, cb := range cbs {
		cb()
	}
	return true
}
