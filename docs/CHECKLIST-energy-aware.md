# Implementation Checklist: Energy-Aware Scene Switching

Reference: `docs/PRD-energy-aware-switching.md`

---

## Phase A1: Config Infrastructure

### A1.1: Add YAML Dependency
- [ ] Run `go get gopkg.in/yaml.v3`
- [ ] Verify `go.mod` updated

### A1.2: Create config.go
- [ ] Define `Config` struct matching YAML schema
- [ ] Define `LedFxConfig` sub-struct (host)
- [ ] Define `DetectionConfig` sub-struct (sensitivity, throttle, energy_window, thresholds)
- [ ] Define `ScenesConfig` sub-struct (reactive, ambient, flash as []string)
- [ ] Implement `LoadConfig(path string) (*Config, error)`
- [ ] Implement `DefaultConfig() *Config` with sensible defaults
- [ ] Implement `(c *Config) Validate() error` to check required fields
- [ ] Handle missing file gracefully with clear error message

### A1.3: Config Validation
- [ ] Verify host URL is valid
- [ ] Verify at least one scene in reactive OR ambient
- [ ] Verify sensitivity in 0.0-1.0 range
- [ ] Verify throttle is positive duration
- [ ] Verify energy_window is positive duration
- [ ] Verify thresholds: 0 < low < high < 1

---

## Phase A2: Init-Config Command

### A2.1: Add --init-config Flag
- [ ] Add `initConfig` flag to main.go
- [ ] Add `configPath` flag (default: `./config.yaml`)

### A2.2: Implement Config Generation
- [ ] Query LedFx for all scenes via `client.ListScenes()`
- [ ] Generate YAML with all scenes listed under reactive (commented as examples)
- [ ] Include helpful comments explaining each section
- [ ] Write to `configPath` location
- [ ] If file exists, prompt or error (don't overwrite silently)
- [ ] Print success message with next steps

### A2.3: Generated Config Template
```yaml
# auto-ledfx configuration
# Edit this file to categorize your scenes

ledfx:
  host: "http://localhost:8888"

detection:
  sensitivity: 0.5
  throttle: 2s
  energy_window: 5s
  energy_low_threshold: 0.3
  energy_high_threshold: 0.7

# Categorize your scenes below:
# - reactive: used during high energy (drops, beats)
# - ambient: used during low energy (buildups, quiet sections)
# - flash: reserved for future use

scenes:
  reactive:
    # - scene-id-1  # Scene Name 1
    # - scene-id-2  # Scene Name 2
  ambient:
    # - scene-id-3  # Scene Name 3
  flash: []
```

---

## Phase A3: Energy Tracking

### A3.1: Define Energy Types
- [ ] Define `EnergyState` type (LOW, MEDIUM, HIGH)
- [ ] Define `EnergyEvent` struct (Time, State, Level float64)
- [ ] Define `EnergyConfig` struct (window duration, thresholds)

### A3.2: Implement EnergyTracker
- [ ] Create `EnergyTracker` struct with:
  - Circular buffer for RMS values
  - Current state (LOW/MEDIUM/HIGH)
  - Envelope follower value
  - Config (thresholds, window size)
  - Calibration min/max (for continuous adaptation)
- [ ] Implement `NewEnergyTracker(cfg EnergyConfig) *EnergyTracker`
- [ ] Implement `(e *EnergyTracker) Process(frame []float32) *EnergyEvent`
  - Calculate frame RMS
  - Update envelope follower (asymmetric: attack=1/8, release=1/512)
  - Update calibration min/max (slow adaptation, e.g., alpha=0.001)
  - Normalize energy to 0-1 using calibrated range
  - Add to circular buffer
  - Calculate rolling average
  - Check state transitions
  - Return EnergyEvent if state changed, nil otherwise

### A3.3: State Machine Logic
- [ ] Implement hysteresis to prevent rapid state flapping
- [ ] State transitions:
  - LOW → MEDIUM: energy > low_threshold
  - MEDIUM → HIGH: energy > high_threshold
  - HIGH → MEDIUM: energy < high_threshold
  - MEDIUM → LOW: energy < low_threshold
- [ ] Consider adding transition cooldown (e.g., min 500ms between state changes)

### A3.4: Circular Buffer
- [ ] Implement ring buffer for energy history
- [ ] Size based on `energy_window` and frame rate (~43 frames/sec at 1024 samples @ 44.1kHz)
- [ ] Calculate rolling average from buffer

---

## Phase A4: Main Loop Integration

### A4.1: Config Loading in main.go
- [ ] Add `--config` flag
- [ ] If config file exists, load and use it
- [ ] If config file missing and --config specified, error
- [ ] If no --config, use CLI flags (backwards compatible)
- [ ] Merge CLI flags with config (CLI overrides config)

### A4.2: Scene Category Management
- [ ] Load scene lists from config
- [ ] Track current category (reactive/ambient)
- [ ] Track current index within category
- [ ] Implement `pickScene(category string) string` function

### A4.3: Energy-Aware Loop
- [ ] Create EnergyTracker alongside Analyzer
- [ ] On each frame:
  - Process through Analyzer (onset detection)
  - Process through EnergyTracker (energy state)
- [ ] On EnergyEvent (state change):
  - If HIGH: switch to first reactive scene
  - If LOW: switch to random ambient scene
  - If MEDIUM: keep current scene
- [ ] On OnsetEvent (beat detected):
  - Only act if current state is HIGH
  - Only act if throttle elapsed
  - Alternate to next reactive scene

### A4.4: Logging & Debug Output
- [ ] Print energy state changes: `ENERGY: LOW → HIGH`
- [ ] Print scene switches with reason: `SWITCH (energy): scene-id`
- [ ] Print beat-triggered switches: `SWITCH (beat): scene-id`
- [ ] Add `--debug` flag for verbose energy level output

### A4.5: Test Energy Mode
- [ ] Add `--test-energy` flag to main.go
- [ ] Implement `runTestEnergy()` function similar to `runTestOnset()`
- [ ] Print real-time: energy level (0-1), current state, rolling average
- [ ] Update output ~10 times/second (every ~4 frames)
- [ ] Show calibration min/max values

---

## Phase A5: Testing & Validation

### A5.1: Unit Tests
- [ ] `config_test.go`: LoadConfig with valid YAML
- [ ] `config_test.go`: LoadConfig with missing file
- [ ] `config_test.go`: Validate() catches invalid configs
- [ ] `analyze_test.go`: EnergyTracker state transitions
- [ ] `analyze_test.go`: Circular buffer behavior

### A5.2: Integration Testing
- [ ] `--init-config` generates valid, parseable YAML
- [ ] Generated config includes all scenes from LedFx
- [ ] App runs with generated config (after user edits)

### A5.3: Manual Testing
- [ ] Test with silent audio → stays in LOW state
- [ ] Test with loud constant audio → goes to HIGH state
- [ ] Test with music (buildup/drop) → transitions match energy
- [ ] Test throttle is respected
- [ ] Test backwards compatibility (no config file)

---

## Phase A6: Documentation

### A6.1: Update README
- [ ] Document config file format
- [ ] Document --init-config workflow
- [ ] Document --config flag
- [ ] Add example config.yaml

### A6.2: Update CHECKLIST.md
- [ ] Add Phase A section with completed tasks
- [ ] Note any tuning recommendations
- [ ] Update context recovery notes

---

## Design Decisions (Resolved)

1. **Energy Normalization**: Auto-calibrate based on observed audio levels. Track min/max over time, scale to 0-1.

2. **Hysteresis Amount**: 10% hysteresis (e.g., rise at 0.7, fall at 0.63).

3. **MEDIUM State Scene Selection**: Keep whatever scene is currently active. No switching during MEDIUM.

4. **Config File Location**: Default to `./config.yaml` (current working directory).

5. **Missing Scenes**: Error and exit if a scene ID in config doesn't exist in LedFx. Strict validation.

6. **Auto-calibration**: Continuous adaptation. Min/max levels slowly adjust over time (no fixed warmup period).

7. **Debug Mode**: Add `--test-energy` flag to visualize energy levels in real-time for debugging/tuning.

---

## File Change Summary

| File | Lines Added (est) | Lines Modified (est) |
|------|-------------------|---------------------|
| `config.go` | ~120 | 0 (new file) |
| `analyze.go` | ~100 | 0 |
| `main.go` | ~100 | ~40 |
| `go.mod` | ~1 | 0 |
| Total | ~321 | ~40 |
