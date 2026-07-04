package epicenter

import (
	"os"
	"path/filepath"

	"github.com/jordih/domino/internal/authserver"
	"github.com/jordih/domino/internal/coverage"
	"github.com/jordih/domino/internal/packs"
	"github.com/jordih/domino/internal/report/ai"
	"gopkg.in/yaml.v3"
)

type Config struct {
	RuntimeHints []packs.RuntimeHint `yaml:"runtime_hints"`
	Coverage     CoverageConfig      `yaml:"coverage"`
	Report       ReportConfig        `yaml:"report"`
}

type ReportConfig struct {
	Provider        string `yaml:"provider"`
	BackendProvider string `yaml:"backend_provider"`
	Output          string `yaml:"output"`
	Server          string `yaml:"server"`
	ClaudeCommand   string `yaml:"claude_command"`
	CodexCommand    string `yaml:"codex_command"`
	Model           string `yaml:"model"`
}

type CoverageConfig struct {
	MappingPath string                  `yaml:"mapping"`
	Mappings    []coverage.MappingEntry `yaml:"mappings"`
}

func Load(root string) (*Config, error) {
	paths := []string{
		filepath.Join(root, ".epicenter", "config.yaml"),
		filepath.Join(root, ".epicenter", "config.yml"),
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, err
		}
		if cfg.Coverage.MappingPath != "" {
			m, err := coverage.LoadMapping(filepath.Join(root, cfg.Coverage.MappingPath))
			if err == nil {
				cfg.Coverage.Mappings = m.Mappings
			}
		}
		return &cfg, nil
	}
	return &Config{}, nil
}

func (c *Config) AllRuntimeHints() []packs.RuntimeHint {
	if c == nil {
		return nil
	}
	return c.RuntimeHints
}

func (c *Config) AIReportConfig() ai.ProviderConfig {
	if c == nil {
		return ai.ProviderConfig{Provider: "auto", Output: "domino-impact.md"}
	}
	out := c.Report.Output
	if out == "" {
		out = "domino-impact.md"
	}
	server := c.Report.Server
	if server == "" {
		server = authserver.DefaultPublicURL()
	}
	provider := c.Report.Provider
	backendProvider := c.Report.BackendProvider
	if provider == "claude" || provider == "codex" {
		backendProvider = provider
		provider = "backend"
	}
	return ai.ProviderConfig{
		Provider:        provider,
		BackendProvider: backendProvider,
		Output:          out,
		Server:          server,
		ClaudeCommand:   c.Report.ClaudeCommand,
		CodexCommand:    c.Report.CodexCommand,
		Model:           c.Report.Model,
	}
}

func ApplyReportProvider(cfg ai.ProviderConfig, name string) ai.ProviderConfig {
	switch name {
	case "claude", "codex":
		cfg.Provider = "backend"
		cfg.BackendProvider = name
	case "":
	default:
		cfg.Provider = name
	}
	return cfg
}
