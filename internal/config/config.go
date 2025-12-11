package config

import (
	"strings"

	"github.com/spf13/viper"
	"go.uber.org/fx"
)

type PrometheusConfig struct {
	BaseURL string `mapstructure:"baseUrl"`
}

type HuggingFaceConfig struct {
	Model string `mapstructure:"model"`
	Token string `mapstructure:"token"`
	URL   string `mapstructure:"url"`
}

type Config struct {
	Prometheus  PrometheusConfig  `mapstructure:"prometheus"`
	HuggingFace HuggingFaceConfig `mapstructure:"huggingFace"`
}

type CLIOverrides struct {
	PrometheusBaseURL string
	HFModel           string
	HFURL             string
	HFToken           string
	ConfigPath        string
}

func LoadConfig(overrides CLIOverrides) (*Config, error) {
	v := viper.New()
	if overrides.ConfigPath != "" {
		v.AddConfigPath(overrides.ConfigPath)
	} else {
		v.AddConfigPath("./internal/config")
	}
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, err
	}

	// 2. Apply CLI overrides (ONLY if provided)
	if overrides.PrometheusBaseURL != "" {
		c.Prometheus.BaseURL = overrides.PrometheusBaseURL
	}

	if overrides.HFModel != "" {
		c.HuggingFace.Model = overrides.HFModel
	}

	if overrides.HFURL != "" {
		c.HuggingFace.URL = overrides.HFURL
	}

	if overrides.HFToken != "" {
		c.HuggingFace.Token = overrides.HFToken
	}
	return &c, nil
}

var Module = fx.Provide(LoadConfig)
