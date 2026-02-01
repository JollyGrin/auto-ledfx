package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	host := flag.String("host", "http://localhost:8888", "LedFx host URL")
	sensitivity := flag.Float64("sensitivity", 0.5, "Detection sensitivity (0.0-1.0)")
	throttle := flag.Duration("throttle", 2*time.Second, "Minimum time between scene switches")
	scenes := flag.String("scenes", "", "Comma-separated scene IDs to alternate (auto-detects if empty)")
	listScenes := flag.Bool("list-scenes", false, "List available scenes and exit")
	activateScene := flag.String("activate", "", "Activate a scene by ID and exit")
	listDevices := flag.Bool("list-devices", false, "List audio capture devices and exit")
	testAudio := flag.Bool("test-audio", false, "Test audio capture (print frame stats)")
	testOnset := flag.Bool("test-onset", false, "Test onset detection (print BEAT on detection)")
	configPath := flag.String("config", "", "Path to config file (default: ./config.yaml if exists)")
	initConfig := flag.Bool("init-config", false, "Generate starter config file and exit")
	testEnergy := flag.Bool("test-energy", false, "Test energy tracking (print levels and state)")
	flag.Parse()

	if *listDevices {
		if err := ListAudioDevices(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *testAudio {
		runTestAudio()
		return
	}

	if *testOnset {
		runTestOnset(*sensitivity)
		return
	}

	if *testEnergy {
		runTestEnergy()
		return
	}

	client := NewClient(*host)

	if *initConfig {
		path := *configPath
		if path == "" {
			path = "./config.yaml"
		}
		if err := GenerateConfig(client, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Config file generated: %s\n", path)
		fmt.Println("\nNext steps:")
		fmt.Println("1. Edit the config file to categorize your scenes")
		fmt.Println("2. Uncomment scene IDs and place them under 'reactive' or 'ambient'")
		fmt.Println("3. Run: ./auto-ledfx --config " + path)
		return
	}

	if *listScenes {
		sceneList, err := client.ListScenes()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Available scenes:")
		for _, s := range sceneList {
			fmt.Printf("  %s: %s\n", s.ID, s.Name)
		}
		return
	}

	if *activateScene != "" {
		if err := client.ActivateScene(*activateScene); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Activated scene: %s\n", *activateScene)
		return
	}

	// Check for config file
	var cfg *Config
	configFile := *configPath
	if configFile == "" {
		// Check if default config exists
		if _, err := os.Stat("./config.yaml"); err == nil {
			configFile = "./config.yaml"
		}
	}

	if configFile != "" {
		var err error
		cfg, err = LoadConfig(configFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Loaded config from: %s\n", configFile)

		// Validate scenes exist in LedFx
		if err := validateScenes(client, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	// Run with config or legacy mode
	if cfg != nil {
		if err := runWithConfig(client, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Legacy mode: no config file
		if err := run(client, *sensitivity, *throttle, *scenes); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func validateScenes(client *Client, cfg *Config) error {
	scenes, err := client.ListScenes()
	if err != nil {
		return fmt.Errorf("failed to list scenes: %w", err)
	}

	sceneMap := make(map[string]bool)
	for _, s := range scenes {
		sceneMap[s.ID] = true
	}

	allConfigScenes := append(append(cfg.Scenes.Reactive, cfg.Scenes.Ambient...), cfg.Scenes.Flash...)
	for _, id := range allConfigScenes {
		if !sceneMap[id] {
			return fmt.Errorf("scene '%s' not found in LedFx", id)
		}
	}
	return nil
}

func run(client *Client, sensitivity float64, throttle time.Duration, sceneArg string) error {
	// Get scene IDs
	var sceneIDs []string
	if sceneArg != "" {
		sceneIDs = strings.Split(sceneArg, ",")
		for i := range sceneIDs {
			sceneIDs[i] = strings.TrimSpace(sceneIDs[i])
		}
	} else {
		// Auto-detect scenes
		sceneList, err := client.ListScenes()
		if err != nil {
			return fmt.Errorf("failed to list scenes: %w", err)
		}
		if len(sceneList) < 2 {
			return fmt.Errorf("need at least 2 scenes, found %d", len(sceneList))
		}
		// Use first 2 scenes
		sceneIDs = []string{sceneList[0].ID, sceneList[1].ID}
		fmt.Printf("Auto-selected scenes: %s, %s\n", sceneList[0].Name, sceneList[1].Name)
	}

	if len(sceneIDs) < 2 {
		return fmt.Errorf("need at least 2 scenes to alternate")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	frames, err := StartCapture(ctx, DefaultAudioConfig())
	if err != nil {
		return fmt.Errorf("failed to start audio capture: %w", err)
	}

	analyzer := NewAnalyzer(sensitivity)

	fmt.Printf("Running (sensitivity=%.2f, throttle=%v)\n", sensitivity, throttle)
	fmt.Printf("Scenes: %v\n", sceneIDs)
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	currentScene := 0
	var lastSwitch time.Time
	switchCount := 0

	for {
		select {
		case frame, ok := <-frames:
			if !ok {
				fmt.Printf("\nStopped. Total scene switches: %d\n", switchCount)
				return nil
			}

			if onset := analyzer.Process(frame); onset != nil {
				if time.Since(lastSwitch) >= throttle {
					sceneID := sceneIDs[currentScene]
					if err := client.ActivateScene(sceneID); err != nil {
						fmt.Fprintf(os.Stderr, "Warning: failed to switch scene: %v\n", err)
					} else {
						switchCount++
						fmt.Printf("SWITCH #%d → %s (strength: %.4f)\n", switchCount, sceneID, onset.Strength)
						currentScene = (currentScene + 1) % len(sceneIDs)
						lastSwitch = time.Now()
					}
				}
			}

		case <-ctx.Done():
			fmt.Printf("\nStopped. Total scene switches: %d\n", switchCount)
			return nil
		}
	}
}

func runTestAudio() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	frames, err := StartCapture(ctx, DefaultAudioConfig())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Capturing audio... (Ctrl+C to stop)")
	frameCount := 0
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case _, ok := <-frames:
			if !ok {
				fmt.Println("\nAudio capture stopped")
				return
			}
			frameCount++
		case <-ticker.C:
			fmt.Printf("Frames/sec: %d\n", frameCount)
			frameCount = 0
		case <-ctx.Done():
			return
		}
	}
}

func runTestOnset(sensitivity float64) {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	frames, err := StartCapture(ctx, DefaultAudioConfig())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	analyzer := NewAnalyzer(sensitivity)
	fmt.Printf("Detecting onsets (sensitivity=%.2f)... (Ctrl+C to stop)\n", sensitivity)

	beatCount := 0
	for {
		select {
		case frame, ok := <-frames:
			if !ok {
				fmt.Printf("\nTotal beats detected: %d\n", beatCount)
				return
			}
			if onset := analyzer.Process(frame); onset != nil {
				beatCount++
				fmt.Printf("BEAT #%d (strength: %.4f)\n", beatCount, onset.Strength)
			}
		case <-ctx.Done():
			fmt.Printf("\nTotal beats detected: %d\n", beatCount)
			return
		}
	}
}

func runTestEnergy() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	frames, err := StartCapture(ctx, DefaultAudioConfig())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	tracker := NewEnergyTracker(DefaultEnergyConfig())
	fmt.Println("Tracking energy levels... (Ctrl+C to stop)")
	fmt.Println("Format: ENERGY: level [STATE] (min:X max:Y)")
	fmt.Println()

	frameCount := 0
	printInterval := 4 // Print every ~4 frames for ~10 updates/second

	for {
		select {
		case frame, ok := <-frames:
			if !ok {
				fmt.Println("\nEnergy tracking stopped")
				return
			}

			event := tracker.Process(frame)
			frameCount++

			// Print state change immediately
			if event != nil {
				fmt.Printf("STATE CHANGE: %s → %s (level: %.2f)\n",
					event.PrevState, event.State, event.Level)
			}

			// Print level periodically
			if frameCount%printInterval == 0 {
				min, max := tracker.CalibrationRange()
				fmt.Printf("ENERGY: %.2f [%s] (min:%.4f max:%.4f)\n",
					tracker.CurrentLevel(), tracker.CurrentState(), min, max)
			}

		case <-ctx.Done():
			fmt.Println("\nEnergy tracking stopped")
			return
		}
	}
}

// SceneManager manages scene selection for different energy states
type SceneManager struct {
	reactive      []string
	ambient       []string
	currentCat    string // "reactive" or "ambient"
	reactiveIndex int
}

func NewSceneManager(reactive, ambient []string) *SceneManager {
	return &SceneManager{
		reactive:      reactive,
		ambient:       ambient,
		currentCat:    "",
		reactiveIndex: 0,
	}
}

func (s *SceneManager) PickAmbient() string {
	if len(s.ambient) == 0 {
		return ""
	}
	s.currentCat = "ambient"
	// Pick random ambient scene
	return s.ambient[rand.Intn(len(s.ambient))]
}

func (s *SceneManager) PickReactive() string {
	if len(s.reactive) == 0 {
		return ""
	}
	s.currentCat = "reactive"
	s.reactiveIndex = 0
	return s.reactive[0]
}

func (s *SceneManager) NextReactive() string {
	if len(s.reactive) == 0 {
		return ""
	}
	s.reactiveIndex = (s.reactiveIndex + 1) % len(s.reactive)
	return s.reactive[s.reactiveIndex]
}

func (s *SceneManager) CurrentCategory() string {
	return s.currentCat
}

func runWithConfig(client *Client, cfg *Config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	frames, err := StartCapture(ctx, DefaultAudioConfig())
	if err != nil {
		return fmt.Errorf("failed to start audio capture: %w", err)
	}

	analyzer := NewAnalyzer(cfg.Detection.Sensitivity)
	energyTracker := NewEnergyTracker(EnergyConfig{
		WindowDuration: cfg.Detection.EnergyWindow,
		LowThreshold:   cfg.Detection.EnergyLowThreshold,
		HighThreshold:  cfg.Detection.EnergyHighThreshold,
		FrameRate:      43.0, // 44100 / 1024
	})
	sceneManager := NewSceneManager(cfg.Scenes.Reactive, cfg.Scenes.Ambient)

	fmt.Printf("Running energy-aware mode (sensitivity=%.2f, throttle=%v)\n",
		cfg.Detection.Sensitivity, cfg.Detection.Throttle)
	fmt.Printf("Energy thresholds: low=%.2f, high=%.2f, window=%v\n",
		cfg.Detection.EnergyLowThreshold, cfg.Detection.EnergyHighThreshold, cfg.Detection.EnergyWindow)
	fmt.Printf("Reactive scenes: %v\n", cfg.Scenes.Reactive)
	fmt.Printf("Ambient scenes: %v\n", cfg.Scenes.Ambient)
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	var lastSwitch time.Time
	switchCount := 0

	for {
		select {
		case frame, ok := <-frames:
			if !ok {
				fmt.Printf("\nStopped. Total scene switches: %d\n", switchCount)
				return nil
			}

			// Process onset detection
			onset := analyzer.Process(frame)

			// Process energy tracking
			energyEvent := energyTracker.Process(frame)

			// Handle energy state changes
			if energyEvent != nil {
				fmt.Printf("ENERGY: %s → %s (level: %.2f)\n",
					energyEvent.PrevState, energyEvent.State, energyEvent.Level)

				var sceneID string
				switch energyEvent.State {
				case EnergyHigh:
					sceneID = sceneManager.PickReactive()
				case EnergyLow:
					sceneID = sceneManager.PickAmbient()
				// MEDIUM: keep current scene
				}

				if sceneID != "" {
					if err := client.ActivateScene(sceneID); err != nil {
						fmt.Fprintf(os.Stderr, "Warning: failed to switch scene: %v\n", err)
					} else {
						switchCount++
						fmt.Printf("SWITCH #%d (energy) → %s\n", switchCount, sceneID)
						lastSwitch = time.Now()
					}
				}
			}

			// Handle beats (only in HIGH state)
			if onset != nil && energyTracker.CurrentState() == EnergyHigh {
				if time.Since(lastSwitch) >= cfg.Detection.Throttle {
					sceneID := sceneManager.NextReactive()
					if sceneID != "" {
						if err := client.ActivateScene(sceneID); err != nil {
							fmt.Fprintf(os.Stderr, "Warning: failed to switch scene: %v\n", err)
						} else {
							switchCount++
							fmt.Printf("SWITCH #%d (beat) → %s (strength: %.4f)\n",
								switchCount, sceneID, onset.Strength)
							lastSwitch = time.Now()
						}
					}
				}
			}

		case <-ctx.Done():
			fmt.Printf("\nStopped. Total scene switches: %d\n", switchCount)
			return nil
		}
	}
}
