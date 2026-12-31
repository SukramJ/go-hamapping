// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"reflect"

	airqualitydef "thingfabric.dev/go-fabric/cluster/spec/airquality"
	booleanstatedef "thingfabric.dev/go-fabric/cluster/spec/booleanstate"
	cameraavstreammanagementdef "thingfabric.dev/go-fabric/cluster/spec/cameraavstreammanagement"
	carbondioxideconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/carbondioxideconcentrationmeasurement"
	carbonmonoxideconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/carbonmonoxideconcentrationmeasurement"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	electricalenergymeasurementdef "thingfabric.dev/go-fabric/cluster/spec/electricalenergymeasurement"
	electricalpowermeasurementdef "thingfabric.dev/go-fabric/cluster/spec/electricalpowermeasurement"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	flowmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/flowmeasurement"
	illuminancemeasurementdef "thingfabric.dev/go-fabric/cluster/spec/illuminancemeasurement"
	keypadinputdef "thingfabric.dev/go-fabric/cluster/spec/keypadinput"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	mediaplaybackdef "thingfabric.dev/go-fabric/cluster/spec/mediaplayback"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	nitrogendioxideconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/nitrogendioxideconcentrationmeasurement"
	occupancysensingdef "thingfabric.dev/go-fabric/cluster/spec/occupancysensing"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	ozoneconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/ozoneconcentrationmeasurement"
	pm10concentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/pm10concentrationmeasurement"
	pm1concentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/pm1concentrationmeasurement"
	pm25concentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/pm25concentrationmeasurement"
	powersourcedef "thingfabric.dev/go-fabric/cluster/spec/powersource"
	powertopologydef "thingfabric.dev/go-fabric/cluster/spec/powertopology"
	pressuremeasurementdef "thingfabric.dev/go-fabric/cluster/spec/pressuremeasurement"
	radonconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/radonconcentrationmeasurement"
	relativehumiditymeasurementdef "thingfabric.dev/go-fabric/cluster/spec/relativehumiditymeasurement"
	rvcoperationalstatedef "thingfabric.dev/go-fabric/cluster/spec/rvcoperationalstate"
	rvcrunmodedef "thingfabric.dev/go-fabric/cluster/spec/rvcrunmode"
	smokecoalarmdef "thingfabric.dev/go-fabric/cluster/spec/smokecoalarm"
	soilmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/soilmeasurement"
	switchclusterdef "thingfabric.dev/go-fabric/cluster/spec/switchcluster"
	temperaturemeasurementdef "thingfabric.dev/go-fabric/cluster/spec/temperaturemeasurement"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	totalvolatileorganiccompoundsconcentrationmeasurementdef "thingfabric.dev/go-fabric/cluster/spec/totalvolatileorganiccompoundsconcentrationmeasurement"
	valveconfigurationandcontroldef "thingfabric.dev/go-fabric/cluster/spec/valveconfigurationandcontrol"
	webrtctransportproviderdef "thingfabric.dev/go-fabric/cluster/spec/webrtctransportprovider"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/schema"
)

// def is what the generator knows of one go-fabric <cluster>def package:
// its import path and alias, the cluster's name and id, and the types it
// reads field names and field types from.
type def struct {
	name    string
	id      datatype.ClusterID
	path    string
	alias   string
	declare reflect.Type
	patch   reflect.Type
	state   reflect.Type
	// server is the typed server (*<cluster>def.Server), whose
	// Record<Event> methods name the cluster's events and their data.
	server reflect.Type
	// definition is the package's Definition (*spec.Cluster) of the Matter
	// version the generator reads (defsAt), read by reflection for an
	// attribute's width, nullability and constraint: internal/arch keeps
	// cluster/spec itself out of internal/gen's imports.
	definition reflect.Value
	// definitionAt is the package's Definition of a version, a nil
	// pointer for one without the cluster.
	definitionAt func(*schema.VersionProfile) reflect.Value
}

const specPath = "thingfabric.dev/go-fabric/cluster/spec/"

func newDef[D, P, S, V, C any](name string, id datatype.ClusterID, pkg string, definition func(*schema.VersionProfile) *C) def {
	return def{
		name: name, id: id, path: specPath + pkg, alias: pkg + "def",
		declare: reflect.TypeFor[D](), patch: reflect.TypeFor[P](), state: reflect.TypeFor[S](),
		server:       reflect.TypeFor[*V](),
		definitionAt: func(p *schema.VersionProfile) reflect.Value { return reflect.ValueOf(definition(p)) },
	}
}

// defPackages are the cluster packages rows may name. A row naming another
// cluster fails generation until its package is listed here.
var defPackages = []def{
	newDef[airqualitydef.Declare, airqualitydef.Patch, airqualitydef.State, airqualitydef.Server](airqualitydef.Name, airqualitydef.ClusterID, "airquality", airqualitydef.Definition),
	newDef[carbondioxideconcentrationmeasurementdef.Declare, carbondioxideconcentrationmeasurementdef.Patch, carbondioxideconcentrationmeasurementdef.State, carbondioxideconcentrationmeasurementdef.Server](carbondioxideconcentrationmeasurementdef.Name, carbondioxideconcentrationmeasurementdef.ClusterID, "carbondioxideconcentrationmeasurement", carbondioxideconcentrationmeasurementdef.Definition),
	newDef[carbonmonoxideconcentrationmeasurementdef.Declare, carbonmonoxideconcentrationmeasurementdef.Patch, carbonmonoxideconcentrationmeasurementdef.State, carbonmonoxideconcentrationmeasurementdef.Server](carbonmonoxideconcentrationmeasurementdef.Name, carbonmonoxideconcentrationmeasurementdef.ClusterID, "carbonmonoxideconcentrationmeasurement", carbonmonoxideconcentrationmeasurementdef.Definition),
	newDef[pm1concentrationmeasurementdef.Declare, pm1concentrationmeasurementdef.Patch, pm1concentrationmeasurementdef.State, pm1concentrationmeasurementdef.Server](pm1concentrationmeasurementdef.Name, pm1concentrationmeasurementdef.ClusterID, "pm1concentrationmeasurement", pm1concentrationmeasurementdef.Definition),
	newDef[pm25concentrationmeasurementdef.Declare, pm25concentrationmeasurementdef.Patch, pm25concentrationmeasurementdef.State, pm25concentrationmeasurementdef.Server](pm25concentrationmeasurementdef.Name, pm25concentrationmeasurementdef.ClusterID, "pm25concentrationmeasurement", pm25concentrationmeasurementdef.Definition),
	newDef[pm10concentrationmeasurementdef.Declare, pm10concentrationmeasurementdef.Patch, pm10concentrationmeasurementdef.State, pm10concentrationmeasurementdef.Server](pm10concentrationmeasurementdef.Name, pm10concentrationmeasurementdef.ClusterID, "pm10concentrationmeasurement", pm10concentrationmeasurementdef.Definition),
	newDef[totalvolatileorganiccompoundsconcentrationmeasurementdef.Declare, totalvolatileorganiccompoundsconcentrationmeasurementdef.Patch, totalvolatileorganiccompoundsconcentrationmeasurementdef.State, totalvolatileorganiccompoundsconcentrationmeasurementdef.Server](totalvolatileorganiccompoundsconcentrationmeasurementdef.Name, totalvolatileorganiccompoundsconcentrationmeasurementdef.ClusterID, "totalvolatileorganiccompoundsconcentrationmeasurement", totalvolatileorganiccompoundsconcentrationmeasurementdef.Definition),
	newDef[nitrogendioxideconcentrationmeasurementdef.Declare, nitrogendioxideconcentrationmeasurementdef.Patch, nitrogendioxideconcentrationmeasurementdef.State, nitrogendioxideconcentrationmeasurementdef.Server](nitrogendioxideconcentrationmeasurementdef.Name, nitrogendioxideconcentrationmeasurementdef.ClusterID, "nitrogendioxideconcentrationmeasurement", nitrogendioxideconcentrationmeasurementdef.Definition),
	newDef[ozoneconcentrationmeasurementdef.Declare, ozoneconcentrationmeasurementdef.Patch, ozoneconcentrationmeasurementdef.State, ozoneconcentrationmeasurementdef.Server](ozoneconcentrationmeasurementdef.Name, ozoneconcentrationmeasurementdef.ClusterID, "ozoneconcentrationmeasurement", ozoneconcentrationmeasurementdef.Definition),
	newDef[radonconcentrationmeasurementdef.Declare, radonconcentrationmeasurementdef.Patch, radonconcentrationmeasurementdef.State, radonconcentrationmeasurementdef.Server](radonconcentrationmeasurementdef.Name, radonconcentrationmeasurementdef.ClusterID, "radonconcentrationmeasurement", radonconcentrationmeasurementdef.Definition),
	newDef[flowmeasurementdef.Declare, flowmeasurementdef.Patch, flowmeasurementdef.State, flowmeasurementdef.Server](flowmeasurementdef.Name, flowmeasurementdef.ClusterID, "flowmeasurement", flowmeasurementdef.Definition),
	newDef[soilmeasurementdef.Declare, soilmeasurementdef.Patch, soilmeasurementdef.State, soilmeasurementdef.Server](soilmeasurementdef.Name, soilmeasurementdef.ClusterID, "soilmeasurement", soilmeasurementdef.Definition),
	newDef[switchclusterdef.Declare, switchclusterdef.Patch, switchclusterdef.State, switchclusterdef.Server](switchclusterdef.Name, switchclusterdef.ClusterID, "switchcluster", switchclusterdef.Definition),
	newDef[rvcrunmodedef.Declare, rvcrunmodedef.Patch, rvcrunmodedef.State, rvcrunmodedef.Server](rvcrunmodedef.Name, rvcrunmodedef.ClusterID, "rvcrunmode", rvcrunmodedef.Definition),
	newDef[rvcoperationalstatedef.Declare, rvcoperationalstatedef.Patch, rvcoperationalstatedef.State, rvcoperationalstatedef.Server](rvcoperationalstatedef.Name, rvcoperationalstatedef.ClusterID, "rvcoperationalstate", rvcoperationalstatedef.Definition),
	newDef[valveconfigurationandcontroldef.Declare, valveconfigurationandcontroldef.Patch, valveconfigurationandcontroldef.State, valveconfigurationandcontroldef.Server](valveconfigurationandcontroldef.Name, valveconfigurationandcontroldef.ClusterID, "valveconfigurationandcontrol", valveconfigurationandcontroldef.Definition),
	newDef[mediaplaybackdef.Declare, mediaplaybackdef.Patch, mediaplaybackdef.State, mediaplaybackdef.Server](mediaplaybackdef.Name, mediaplaybackdef.ClusterID, "mediaplayback", mediaplaybackdef.Definition),
	newDef[keypadinputdef.Declare, keypadinputdef.Patch, keypadinputdef.State, keypadinputdef.Server](keypadinputdef.Name, keypadinputdef.ClusterID, "keypadinput", keypadinputdef.Definition),
	newDef[booleanstatedef.Declare, booleanstatedef.Patch, booleanstatedef.State, booleanstatedef.Server](booleanstatedef.Name, booleanstatedef.ClusterID, "booleanstate", booleanstatedef.Definition),
	newDef[colorcontroldef.Declare, colorcontroldef.Patch, colorcontroldef.State, colorcontroldef.Server](colorcontroldef.Name, colorcontroldef.ClusterID, "colorcontrol", colorcontroldef.Definition),
	newDef[doorlockdef.Declare, doorlockdef.Patch, doorlockdef.State, doorlockdef.Server](doorlockdef.Name, doorlockdef.ClusterID, "doorlock", doorlockdef.Definition),
	newDef[electricalenergymeasurementdef.Declare, electricalenergymeasurementdef.Patch, electricalenergymeasurementdef.State, electricalenergymeasurementdef.Server](electricalenergymeasurementdef.Name, electricalenergymeasurementdef.ClusterID, "electricalenergymeasurement", electricalenergymeasurementdef.Definition),
	newDef[electricalpowermeasurementdef.Declare, electricalpowermeasurementdef.Patch, electricalpowermeasurementdef.State, electricalpowermeasurementdef.Server](electricalpowermeasurementdef.Name, electricalpowermeasurementdef.ClusterID, "electricalpowermeasurement", electricalpowermeasurementdef.Definition),
	newDef[fancontroldef.Declare, fancontroldef.Patch, fancontroldef.State, fancontroldef.Server](fancontroldef.Name, fancontroldef.ClusterID, "fancontrol", fancontroldef.Definition),
	newDef[illuminancemeasurementdef.Declare, illuminancemeasurementdef.Patch, illuminancemeasurementdef.State, illuminancemeasurementdef.Server](illuminancemeasurementdef.Name, illuminancemeasurementdef.ClusterID, "illuminancemeasurement", illuminancemeasurementdef.Definition),
	newDef[levelcontroldef.Declare, levelcontroldef.Patch, levelcontroldef.State, levelcontroldef.Server](levelcontroldef.Name, levelcontroldef.ClusterID, "levelcontrol", levelcontroldef.Definition),
	newDef[modeselectdef.Declare, modeselectdef.Patch, modeselectdef.State, modeselectdef.Server](modeselectdef.Name, modeselectdef.ClusterID, "modeselect", modeselectdef.Definition),
	newDef[occupancysensingdef.Declare, occupancysensingdef.Patch, occupancysensingdef.State, occupancysensingdef.Server](occupancysensingdef.Name, occupancysensingdef.ClusterID, "occupancysensing", occupancysensingdef.Definition),
	newDef[onoffdef.Declare, onoffdef.Patch, onoffdef.State, onoffdef.Server](onoffdef.Name, onoffdef.ClusterID, "onoff", onoffdef.Definition),
	newDef[powersourcedef.Declare, powersourcedef.Patch, powersourcedef.State, powersourcedef.Server](powersourcedef.Name, powersourcedef.ClusterID, "powersource", powersourcedef.Definition),
	newDef[powertopologydef.Declare, powertopologydef.Patch, powertopologydef.State, powertopologydef.Server](powertopologydef.Name, powertopologydef.ClusterID, "powertopology", powertopologydef.Definition),
	newDef[pressuremeasurementdef.Declare, pressuremeasurementdef.Patch, pressuremeasurementdef.State, pressuremeasurementdef.Server](pressuremeasurementdef.Name, pressuremeasurementdef.ClusterID, "pressuremeasurement", pressuremeasurementdef.Definition),
	newDef[relativehumiditymeasurementdef.Declare, relativehumiditymeasurementdef.Patch, relativehumiditymeasurementdef.State, relativehumiditymeasurementdef.Server](relativehumiditymeasurementdef.Name, relativehumiditymeasurementdef.ClusterID, "relativehumiditymeasurement", relativehumiditymeasurementdef.Definition),
	newDef[smokecoalarmdef.Declare, smokecoalarmdef.Patch, smokecoalarmdef.State, smokecoalarmdef.Server](smokecoalarmdef.Name, smokecoalarmdef.ClusterID, "smokecoalarm", smokecoalarmdef.Definition),
	newDef[temperaturemeasurementdef.Declare, temperaturemeasurementdef.Patch, temperaturemeasurementdef.State, temperaturemeasurementdef.Server](temperaturemeasurementdef.Name, temperaturemeasurementdef.ClusterID, "temperaturemeasurement", temperaturemeasurementdef.Definition),
	newDef[thermostatdef.Declare, thermostatdef.Patch, thermostatdef.State, thermostatdef.Server](thermostatdef.Name, thermostatdef.ClusterID, "thermostat", thermostatdef.Definition),
	newDef[cameraavstreammanagementdef.Declare, cameraavstreammanagementdef.Patch, cameraavstreammanagementdef.State, cameraavstreammanagementdef.Server](cameraavstreammanagementdef.Name, cameraavstreammanagementdef.ClusterID, "cameraavstreammanagement", cameraavstreammanagementdef.Definition),
	newDef[webrtctransportproviderdef.Declare, webrtctransportproviderdef.Patch, webrtctransportproviderdef.State, webrtctransportproviderdef.Server](webrtctransportproviderdef.Name, webrtctransportproviderdef.ClusterID, "webrtctransportprovider", webrtctransportproviderdef.Definition),
	newDef[windowcoveringdef.Declare, windowcoveringdef.Patch, windowcoveringdef.State, windowcoveringdef.Server](windowcoveringdef.Name, windowcoveringdef.ClusterID, "windowcovering", windowcoveringdef.Definition),
}

// defsAt are the defPackages by name with the definitions of p's Matter
// version; a cluster the version does not have is not among them.
func defsAt(p *schema.VersionProfile) map[string]def {
	m := make(map[string]def, len(defPackages))
	for i := range defPackages {
		if at := defPackages[i].definitionAt(p); !at.IsNil() {
			d := defPackages[i]
			d.definition = at
			m[d.name] = d
		}
	}
	return m
}

// aliasOf is the alias of a def package by import path.
func aliasOf(path string) (string, bool) {
	for i := range defPackages {
		if defPackages[i].path == path {
			return defPackages[i].alias, true
		}
	}
	return "", false
}
