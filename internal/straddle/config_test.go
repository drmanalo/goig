package straddle

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func envOf(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func baseEnv() map[string]string {
	return map[string]string{"WEBHOOK_SECRET": "0123456789abcdef0123", "IG_USERNAME": "u",
		"IG_PASSWORD": "hunter2pw", "IG_API_KEY": "apikey123", "EPICS": "GBPUSD=CS.D.GBPUSD.MINI.IP:10000"}
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(envOf(baseEnv()))
	require.NoError(t, err)
	assert.True(t, cfg.DryRun)
	assert.Equal(t, 1.0, cfg.Size)
	assert.Equal(t, map[string]Epic{"GBPUSD": {"CS.D.GBPUSD.MINI.IP", 10000}}, cfg.Epics)
	assert.Empty(t, cfg.AllowedIPs)
	assert.Equal(t, "8080", cfg.Port)
	assert.NotContains(t, fmt.Sprintf("%v %+v %s", cfg, cfg, cfg), "0123456789abcdef0123") // kept out of logs
}

func TestValuesFromTheConfigMap(t *testing.T) {
	env := baseEnv()
	for k, v := range map[string]string{"DRY_RUN": "false", "SIZE": "0.5",
		"EPICS":       "gbpusd=CS.D.GBPUSD.MINI.IP:10000, EURUSD=CS.D.EURUSD.CFD.IP",
		"ALLOWED_IPS": "52.89.214.238, 34.212.75.30", "CLIENT_IP_HEADER": "X-Real-Ip", "TRADINGVIEW_PORT": "9000"} {
		env[k] = v
	}
	cfg, err := Load(envOf(env))
	require.NoError(t, err)
	assert.False(t, cfg.DryRun)
	assert.Equal(t, 0.5, cfg.Size)
	assert.Equal(t, map[string]Epic{"GBPUSD": {"CS.D.GBPUSD.MINI.IP", 10000}, "EURUSD": {"CS.D.EURUSD.CFD.IP", 1}}, cfg.Epics)
	assert.Equal(t, []string{"52.89.214.238", "34.212.75.30"}, cfg.AllowedIPs)
	assert.Equal(t, "X-Real-Ip", cfg.ClientIPHeader)
	assert.Equal(t, "9000", cfg.Port)
}

func TestRefused(t *testing.T) {
	for why, change := range map[string]func(map[string]string){
		"16 characters":  func(e map[string]string) { e["WEBHOOK_SECRET"] = "short" },
		"IG_API_KEY":     func(e map[string]string) { delete(e, "IG_API_KEY") },
		"EPICS is not":   func(e map[string]string) { delete(e, "EPICS") },
		"DEMO":           func(e map[string]string) { e["IG_ENV"] = "LIVE" },
		"must look like": func(e map[string]string) { e["EPICS"] = "GBPUSD" },
		"SIZE":           func(e map[string]string) { e["SIZE"] = "lots" },
	} {
		t.Run(why, func(t *testing.T) {
			env := baseEnv()
			change(env)
			_, err := Load(envOf(env))
			assert.ErrorContains(t, err, why)
		})
	}
	for _, bad := range []string{"GBPUSD", "GBPUSD=CS.D.GBPUSD.MINI.IP:x", "GBPUSD=CS.D.GBPUSD.MINI.IP:0", "=CS.D.X"} {
		_, err := ParseEpics(bad)
		assert.ErrorContains(t, err, "must look like", bad)
	}
}
