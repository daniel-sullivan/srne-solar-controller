package serve

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/daniel-sullivan/srne-solar-controller/inverter"
)

func switchKeys(switches []controlSwitch) []string {
	keys := make([]string, 0, len(switches))
	for _, sw := range switches {
		keys = append(keys, sw.Key)
	}
	return keys
}

func TestBatteryStandbySwitch_OffByDefault(t *testing.T) {
	hub := NewHub(nil, time.Hour, time.Hour)

	assert.False(t, hub.BatteryStandbySwitch())
	assert.NotContains(t, switchKeys(hub.ControlSwitches()), "battery_to_ups_load")
	assert.Nil(t, findSwitch(hub, "battery_to_ups_load"))

	// The command must be refused before anything reaches the inverter.
	err := executeControl(context.Background(), hub, "battery_to_ups_load", "OFF")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown control")
}

func TestBatteryStandbySwitch_EnabledAddsSwitch(t *testing.T) {
	standard := len(controlSwitches)
	hub := NewHub(nil, time.Hour, time.Hour)
	hub.SetBatteryStandbySwitch(true)

	keys := switchKeys(hub.ControlSwitches())
	assert.Len(t, keys, standard+1)
	assert.Contains(t, keys, "battery_to_ups_load")
	assert.NotNil(t, findSwitch(hub, "battery_to_ups_load"))
	assert.Equal(t, standard, len(controlSwitches), "the standard switch list must not change")

	hub.SetBatteryStandbySwitch(false)
	assert.NotContains(t, switchKeys(hub.ControlSwitches()), "battery_to_ups_load")
}

func TestBatteryStandbySwitch_State(t *testing.T) {
	settings := &inverter.Settings{}

	settings.Inverter.BatteryToUPSLoad = 1
	assert.Equal(t, "ON", batteryStandbySwitch.StateFunc(settings))

	settings.Inverter.BatteryToUPSLoad = 0
	assert.Equal(t, "OFF", batteryStandbySwitch.StateFunc(settings))
}

func TestBatteryStandbySwitch_RejectsOtherPayloads(t *testing.T) {
	hub := NewHub(nil, time.Hour, time.Hour)
	hub.SetBatteryStandbySwitch(true)

	err := executeControl(context.Background(), hub, "battery_to_ups_load", "2")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid switch payload")
}

func TestLoadConfig_BatteryStandbySwitch(t *testing.T) {
	path := writeConfig(t, `
[server]
battery_standby_switch = true

[[inverter]]
host = "10.0.0.1"
`)
	cfg, err := LoadConfig(path)
	require.NoError(t, err)
	assert.True(t, cfg.Server.BatteryStandbySwitch)

	path = writeConfig(t, `
[[inverter]]
host = "10.0.0.1"
`)
	cfg, err = LoadConfig(path)
	require.NoError(t, err)
	assert.False(t, cfg.Server.BatteryStandbySwitch, "off unless asked for")
}
