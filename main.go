package main

import (
	"context"
	"flag"
	"fmt"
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

	client := NewClient(*host)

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

	// No test mode flags - run the main loop
	if err := run(client, *sensitivity, *throttle, *scenes); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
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
