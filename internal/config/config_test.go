package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cfgDir := filepath.Join(tmpDir, "internal/config")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))

	yamlContent := `
prometheus:
  baseUrl: "http://localhost:9090"
huggingFace:
  model: "google/gemma"
  url: "https://router.huggingface.co"
  token: "default-token"
`
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(yamlContent), 0o644))

	viper.Reset()
	viper.AddConfigPath(cfgDir)

	t.Run("Loads default config", func(t *testing.T) {
		cfg, err := LoadConfig(CLIOverrides{
			ConfigPath: cfgDir,
		})
		require.NoError(t, err)

		require.Equal(t, "http://localhost:9090", cfg.Prometheus.BaseURL)
		require.Equal(t, "google/gemma", cfg.HuggingFace.Model)
		require.Equal(t, "https://router.huggingface.co", cfg.HuggingFace.URL)
		require.Equal(t, "default-token", cfg.HuggingFace.Token)
	})

	t.Run("Applies CLI overrides", func(t *testing.T) {
		overrides := CLIOverrides{
			PrometheusBaseURL: "http://override-prom:9090",
			HFModel:           "mistral-7b",
			HFURL:             "https://override-hf",
			HFToken:           "override-token",
			ConfigPath:        cfgDir,
		}

		cfg, err := LoadConfig(overrides)
		require.NoError(t, err)

		require.Equal(t, "http://override-prom:9090", cfg.Prometheus.BaseURL)
		require.Equal(t, "mistral-7b", cfg.HuggingFace.Model)
		require.Equal(t, "https://override-hf", cfg.HuggingFace.URL)
		require.Equal(t, "override-token", cfg.HuggingFace.Token)
	})
}
