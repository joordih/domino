package epicenter_test

import (
	"testing"

	"github.com/jordih/domino/internal/epicenter"
)

func TestApplyReportProviderClaude(t *testing.T) {
	var c epicenter.Config
	cfg := epicenter.ApplyReportProvider(c.AIReportConfig(), "claude")
	if cfg.Provider != "backend" || cfg.BackendProvider != "claude" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestAIReportConfigProviderClaude(t *testing.T) {
	cfg := (&epicenter.Config{Report: epicenter.ReportConfig{Provider: "claude"}}).AIReportConfig()
	if cfg.Provider != "backend" || cfg.BackendProvider != "claude" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
