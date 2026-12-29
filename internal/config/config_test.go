package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	for env, value := range defaults {
		t.Setenv(string(env), value)
	}
	t.Setenv(string(BaseURL), "http://localhost:8080")
	t.Setenv(string(OpenAQAPIKey), "test-key")
	t.Setenv(string(FirebaseProjectID), "test-project")
	t.Setenv(string(LogLevel), "debug")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, slog.LevelDebug, cfg.Server.LogLevel)
	require.Equal(t, 8*time.Hour, cfg.Job.CachePurgeInterval)

	for _, tc := range []struct {
		env   EnvVar
		value string
	}{
		{LogLevel, "invalid"},
		{CachePurgeInterval, "invalid"},
		{CachePurgeInterval, "0s"},
		{CachePurgeInterval, "-1s"},
		{CountryAPIURL, ""},
		{OpenAQAPIKey, ""},
		{FirebaseProjectID, ""},
	} {
		t.Run(string(tc.env)+"="+tc.value, func(t *testing.T) {
			t.Setenv(string(tc.env), tc.value)
			_, err := Load()
			require.ErrorContains(t, err, string(tc.env))
		})
	}
}
