// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/datatype"
)

// setpointsWithinLimits clamps the setpoints p sets to the effective
// limits go-fabric holds them to: the user limit bounded by the absolute
// one (go-fabric cluster/thermo/setpoints.go effectiveLimits and
// assertSetpointWithinLimits at v0.38.0, matter.js ThermostatServer
// #assertSetpointWithinLimits). A limit p sets wins over the server's. A
// reading beyond the limits (a target Home Assistant reports above its own
// max_temp) is set at the limit it passed instead of being refused, as
// every other attribute's range (decision 94). A limit the server does
// not answer bounds nothing.
func (b *binding) setpointsWithinLimits(p *thermostatdef.Patch) {
	srv := b.server(thermostatdef.ClusterID)
	if srv == nil {
		return
	}
	read := func(id datatype.AttributeID, set *int16) (int64, bool) {
		if set != nil {
			return int64(*set), true
		}
		v, ok := srv.MatterRead(ownRead, id)
		if !ok {
			return 0, false
		}
		return toInt(v)
	}
	within := func(sp *int16, absMin, userMin, userMax, absMax int64, haveAbsMin, haveMin, haveMax, haveAbsMax bool) {
		if sp == nil {
			return
		}
		lo, hi := int64(-1<<15), int64(1<<15-1)
		if haveAbsMin {
			lo = max(lo, absMin)
		}
		if haveMin {
			lo = max(lo, userMin)
		}
		if haveMax {
			hi = min(hi, userMax)
		}
		if haveAbsMax {
			hi = min(hi, absMax)
		}
		if lo > hi {
			return
		}
		*sp = int16(min(max(int64(*sp), lo), hi)) //nolint:gosec // lo..hi lies within int16
	}
	aMinH, okAMinH := read(thermostatdef.AttrAbsMinHeatSetpointLimit, p.AbsMinHeatSetpointLimit)
	minH, okMinH := read(thermostatdef.AttrMinHeatSetpointLimit, p.MinHeatSetpointLimit)
	maxH, okMaxH := read(thermostatdef.AttrMaxHeatSetpointLimit, p.MaxHeatSetpointLimit)
	aMaxH, okAMaxH := read(thermostatdef.AttrAbsMaxHeatSetpointLimit, p.AbsMaxHeatSetpointLimit)
	within(p.OccupiedHeatingSetpoint, aMinH, minH, maxH, aMaxH, okAMinH, okMinH, okMaxH, okAMaxH)
	within(p.UnoccupiedHeatingSetpoint, aMinH, minH, maxH, aMaxH, okAMinH, okMinH, okMaxH, okAMaxH)
	aMinC, okAMinC := read(thermostatdef.AttrAbsMinCoolSetpointLimit, p.AbsMinCoolSetpointLimit)
	minC, okMinC := read(thermostatdef.AttrMinCoolSetpointLimit, p.MinCoolSetpointLimit)
	maxC, okMaxC := read(thermostatdef.AttrMaxCoolSetpointLimit, p.MaxCoolSetpointLimit)
	aMaxC, okAMaxC := read(thermostatdef.AttrAbsMaxCoolSetpointLimit, p.AbsMaxCoolSetpointLimit)
	within(p.OccupiedCoolingSetpoint, aMinC, minC, maxC, aMaxC, okAMinC, okMinC, okMaxC, okAMaxC)
	within(p.UnoccupiedCoolingSetpoint, aMinC, minC, maxC, aMaxC, okAMinC, okMinC, okMaxC, okAMaxC)
}
