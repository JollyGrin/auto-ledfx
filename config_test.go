package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.LedFx.Host != "http://localhost:8888" {
		t.Errorf("expected default host http://localhost:8888, got %s", cfg.LedFx.Host)
	}
	if cfg.Detection.Sensitivity != 0.5 {
		t.Errorf("expected default sensitivity 0.5, got %f", cfg.Detection.Sensitivity)
	}
	if cfg.Detection.Throttle != 2*time.Second {
		t.Errorf("expected default throttle 2s, got %v", cfg.Detection.Throttle)
	}
	if cfg.Detection.EnergyWindow != 5*time.Second {
		t.Errorf("expected default energy_window 5s, got %v", cfg.Detection.EnergyWindow)
	}
	if cfg.Detection.EnergyLowThreshold != 0.3 {
		t.Errorf("expected default energy_low_threshold 0.3, got %f", cfg.Detection.EnergyLowThreshold)
	}
	if cfg.Detection.EnergyHighThreshold != 0.7 {
		t.Errorf("expected default energy_high_threshold 0.7, got %f", cfg.Detection.EnergyHighThreshold)
	}
}

func TestLoadConfigValid(t *testing.T) {
	content := `
ledfx:
  host: "http://localhost:9999"
detection:
  sensitivity: 0.7
  throttle: 3s
  energy_window: 10s
  energy_low_threshold: 0.2
  energy_high_threshold: 0.8
scenes:
  reactive:
    - scene-1
    - scene-2
  ambient:
    - scene-3
  flash: []
`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.LedFx.Host != "http://localhost:9999" {
		t.Errorf("expected host http://localhost:9999, got %s", cfg.LedFx.Host)
	}
	if cfg.Detection.Sensitivity != 0.7 {
		t.Errorf("expected sensitivity 0.7, got %f", cfg.Detection.Sensitivity)
	}
	if cfg.Detection.Throttle != 3*time.Second {
		t.Errorf("expected throttle 3s, got %v", cfg.Detection.Throttle)
	}
	if len(cfg.Scenes.Reactive) != 2 {
		t.Errorf("expected 2 reactive scenes, got %d", len(cfg.Scenes.Reactive))
	}
	if len(cfg.Scenes.Ambient) != 1 {
		t.Errorf("expected 1 ambient scene, got %d", len(cfg.Scenes.Ambient))
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestValidateEmptyHost(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LedFx.Host = ""
	cfg.Scenes.Reactive = []string{"scene-1"}

	if err := cfg.Validate(); err == nil {
		t.Error("expected error for empty host, got nil")
	}
}

func TestValidateNoScenes(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scenes.Reactive = []string{}
	cfg.Scenes.Ambient = []string{}

	if err := cfg.Validate(); err == nil {
		t.Error("expected error for no scenes, got nil")
	}
}

func TestValidateSensitivityOutOfRange(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scenes.Reactive = []string{"scene-1"}

	cfg.Detection.Sensitivity = -0.1
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for sensitivity < 0, got nil")
	}

	cfg.Detection.Sensitivity = 1.1
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for sensitivity > 1, got nil")
	}
}

func TestValidateThresholdOrder(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scenes.Reactive = []string{"scene-1"}
	cfg.Detection.EnergyLowThreshold = 0.8
	cfg.Detection.EnergyHighThreshold = 0.3

	if err := cfg.Validate(); err == nil {
		t.Error("expected error for low > high threshold, got nil")
	}
}

func TestValidateThrottleZero(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scenes.Reactive = []string{"scene-1"}
	cfg.Detection.Throttle = 0

	if err := cfg.Validate(); err == nil {
		t.Error("expected error for zero throttle, got nil")
	}
}

func TestValidateEnergyWindowZero(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scenes.Reactive = []string{"scene-1"}
	cfg.Detection.EnergyWindow = 0

	if err := cfg.Validate(); err == nil {
		t.Error("expected error for zero energy_window, got nil")
	}
}
