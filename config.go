package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LedFx     LedFxConfig     `yaml:"ledfx"`
	Detection DetectionConfig `yaml:"detection"`
	Scenes    ScenesConfig    `yaml:"scenes"`
}

type LedFxConfig struct {
	Host string `yaml:"host"`
}

type DetectionConfig struct {
	Sensitivity         float64       `yaml:"sensitivity"`
	Throttle            time.Duration `yaml:"throttle"`
	EnergyWindow        time.Duration `yaml:"energy_window"`
	EnergyLowThreshold  float64       `yaml:"energy_low_threshold"`
	EnergyHighThreshold float64       `yaml:"energy_high_threshold"`
}

type ScenesConfig struct {
	Reactive []string `yaml:"reactive"`
	Ambient  []string `yaml:"ambient"`
	Flash    []string `yaml:"flash"`
}

func DefaultConfig() *Config {
	return &Config{
		LedFx: LedFxConfig{
			Host: "http://localhost:8888",
		},
		Detection: DetectionConfig{
			Sensitivity:         0.5,
			Throttle:            2 * time.Second,
			EnergyWindow:        5 * time.Second,
			EnergyLowThreshold:  0.3,
			EnergyHighThreshold: 0.7,
		},
		Scenes: ScenesConfig{
			Reactive: []string{},
			Ambient:  []string{},
			Flash:    []string{},
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.LedFx.Host == "" {
		return fmt.Errorf("ledfx.host is required")
	}

	// Check that at least one scene category has scenes
	if len(c.Scenes.Reactive) == 0 && len(c.Scenes.Ambient) == 0 {
		return fmt.Errorf("at least one scene must be configured in reactive or ambient")
	}

	if c.Detection.Sensitivity < 0.0 || c.Detection.Sensitivity > 1.0 {
		return fmt.Errorf("detection.sensitivity must be between 0.0 and 1.0")
	}

	if c.Detection.Throttle <= 0 {
		return fmt.Errorf("detection.throttle must be positive")
	}

	if c.Detection.EnergyWindow <= 0 {
		return fmt.Errorf("detection.energy_window must be positive")
	}

	if c.Detection.EnergyLowThreshold <= 0 || c.Detection.EnergyLowThreshold >= 1 {
		return fmt.Errorf("detection.energy_low_threshold must be between 0 and 1 (exclusive)")
	}

	if c.Detection.EnergyHighThreshold <= 0 || c.Detection.EnergyHighThreshold >= 1 {
		return fmt.Errorf("detection.energy_high_threshold must be between 0 and 1 (exclusive)")
	}

	if c.Detection.EnergyLowThreshold >= c.Detection.EnergyHighThreshold {
		return fmt.Errorf("detection.energy_low_threshold must be less than energy_high_threshold")
	}

	return nil
}

func GenerateConfig(client *Client, path string) error {
	// Check if file already exists
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("config file already exists: %s (delete it first to regenerate)", path)
	}

	// Query LedFx for scenes
	scenes, err := client.ListScenes()
	if err != nil {
		return fmt.Errorf("failed to list scenes from LedFx: %w", err)
	}

	// Sort scenes by name for consistent output
	sort.Slice(scenes, func(i, j int) bool {
		return scenes[i].Name < scenes[j].Name
	})

	// Build scene list comment
	var sceneComments strings.Builder
	for _, s := range scenes {
		sceneComments.WriteString(fmt.Sprintf("    # - %s  # %s\n", s.ID, s.Name))
	}
	sceneList := sceneComments.String()

	// Generate config content
	content := fmt.Sprintf(`# auto-ledfx configuration
# Edit this file to categorize your scenes

ledfx:
  host: "%s"

detection:
  sensitivity: 0.5           # 0.0-1.0, onset detection sensitivity
  throttle: 2s               # min time between scene switches
  energy_window: 5s          # rolling window for energy calculation
  energy_low_threshold: 0.3  # below this = LOW state
  energy_high_threshold: 0.7 # above this = HIGH state

# Categorize your scenes below:
# - reactive: used during high energy (drops, beats)
# - ambient: used during low energy (buildups, quiet sections)
# - flash: reserved for future use
#
# Available scenes from LedFx:
%s
scenes:
  reactive:
    # Uncomment and add scene IDs for high-energy reactive scenes
    # Example:
    # - scene-id-here
  ambient:
    # Uncomment and add scene IDs for low-energy ambient scenes
    # Example:
    # - scene-id-here
  flash: []
`, client.BaseURL, sceneList)

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
