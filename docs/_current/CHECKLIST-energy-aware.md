# Implementation Checklist: Energy-Aware Scene Switching

Reference: `docs/PRD-energy-aware-switching.md`

---

## Phase A1: Config Infrastructure

### A1.1: Add YAML Dependency
- [x] Run `go get gopkg.in/yaml.v3`
- [x] Verify `go.mod` updated

### A1.2: Create config.go
- [x] Define `Config` struct matching YAML schema
- [x] Define `LedFxConfig` sub-struct (host)
- [x] Define `DetectionConfig` sub-struct (sensitivity, throttle, energy_window, thresholds)
- [x] Define `ScenesConfig` sub-struct (reactive, ambient, flash as []string)
- [x] Implement `LoadConfig(path string) (*Config, error)`
- [x] Implement `DefaultConfig() *Config` with sensible defaults
- [x] Implement `(c *Config) Validate() error` to check required fields
- [x] Handle missing file gracefully with clear error message

### A1.3: Config Validation
- [x] Verify host URL is valid
- [x] Verify at least one scene in reactive OR ambient
- [x] Verify sensitivity in 0.0-1.0 range
- [x] Verify throttle is positive duration
- [x] Verify energy_window is positive duration
- [x] Verify thresholds: 0 < low < high < 1

---

## Phase A2: Init-Config Command

### A2.1: Add --init-config Flag
- [x] Add `initConfig` flag to main.go
- [x] Add `configPath` flag (default: `./config.yaml`)

### A2.2: Implement Config Generation
- [x] Query LedFx for all scenes via `client.ListScenes()`
- [x] Generate YAML with all scenes listed under reactive (commented as examples)
- [x] Include helpful comments explaining each section
- [x] Write to `configPath` location
- [x] If file exists, prompt or error (don't overwrite silently)
- [x] Print success message with next steps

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
- [x] Define `EnergyState` type (LOW, MEDIUM, HIGH)
- [x] Define `EnergyEvent` struct (Time, State, Level float64)
- [x] Define `EnergyConfig` struct (window duration, thresholds)

### A3.2: Implement EnergyTracker
- [x] Create `EnergyTracker` struct with:
  - Circular buffer for RMS values
  - Current state (LOW/MEDIUM/HIGH)
  - Envelope follower value
  - Config (thresholds, window size)
  - Calibration min/max (for continuous adaptation)
- [x] Implement `NewEnergyTracker(cfg EnergyConfig) *EnergyTracker`
- [x] Implement `(e *EnergyTracker) Process(frame []float32) *EnergyEvent`
  - Calculate frame RMS
  - Update envelope follower (asymmetric: attack=1/8, release=1/512)
  - Update calibration min/max (slow adaptation, e.g., alpha=0.001)
  - Normalize energy to 0-1 using calibrated range
  - Add to circular buffer
  - Calculate rolling average
  - Check state transitions
  - Return EnergyEvent if state changed, nil otherwise

### A3.3: State Machine Logic
- [x] Implement hysteresis to prevent rapid state flapping (10% hysteresis)
- [x] State transitions:
  - LOW → MEDIUM: energy > low_threshold
  - MEDIUM → HIGH: energy > high_threshold
  - HIGH → MEDIUM: energy < high_threshold * 0.9
  - MEDIUM → LOW: energy < low_threshold * 0.9
- [ ] Consider adding transition cooldown (e.g., min 500ms between state changes) - deferred

### A3.4: Circular Buffer
- [x] Implement ring buffer for energy history
- [x] Size based on `energy_window` and frame rate (~43 frames/sec at 1024 samples @ 44.1kHz)
- [x] Calculate rolling average from buffer

---

## Phase A4: Main Loop Integration

### A4.1: Config Loading in main.go
- [x] Add `--config` flag
- [x] If config file exists, load and use it
- [x] If config file missing and --config specified, error
- [x] If no --config, use CLI flags (backwards compatible)
- [ ] Merge CLI flags with config (CLI overrides config) - deferred, not needed for MVP

### A4.2: Scene Category Management
- [x] Load scene lists from config
- [x] Track current category (reactive/ambient)
- [x] Track current index within category
- [x] Implement SceneManager with PickAmbient(), PickReactive(), NextReactive()

### A4.3: Energy-Aware Loop
- [x] Create EnergyTracker alongside Analyzer
- [x] On each frame:
  - Process through Analyzer (onset detection)
  - Process through EnergyTracker (energy state)
- [x] On EnergyEvent (state change):
  - If HIGH: switch to first reactive scene
  - If LOW: switch to random ambient scene
  - If MEDIUM: keep current scene
- [x] On OnsetEvent (beat detected):
  - Only act if current state is HIGH
  - Only act if throttle elapsed
  - Alternate to next reactive scene

### A4.4: Logging & Debug Output
- [x] Print energy state changes: `ENERGY: LOW → HIGH`
- [x] Print scene switches with reason: `SWITCH (energy): scene-id`
- [x] Print beat-triggered switches: `SWITCH (beat): scene-id`
- [ ] Add `--debug` flag for verbose energy level output - deferred, use --test-energy instead

### A4.5: Test Energy Mode
- [x] Add `--test-energy` flag to main.go
- [x] Implement `runTestEnergy()` function similar to `runTestOnset()`
- [x] Print real-time: energy level (0-1), current state, rolling average
- [x] Update output ~10 times/second (every ~4 frames)
- [x] Show calibration min/max values

---

## Phase A5: Testing & Validation

### A5.1: Unit Tests
- [x] `config_test.go`: LoadConfig with valid YAML
- [x] `config_test.go`: LoadConfig with missing file
- [x] `config_test.go`: Validate() catches invalid configs
- [x] `analyze_test.go`: EnergyTracker state transitions
- [x] `analyze_test.go`: Circular buffer behavior

### A5.2: Integration Testing
- [x] `--init-config` generates valid, parseable YAML (code implemented)
- [ ] Generated config includes all scenes from LedFx (requires running LedFx)
- [ ] App runs with generated config (after user edits) (requires running LedFx)

### A5.3: Manual Testing
- [ ] Test with silent audio → stays in LOW state
- [ ] Test with loud constant audio → goes to HIGH state
- [ ] Test with music (buildup/drop) → transitions match energy
- [ ] Test throttle is respected
- [x] Test backwards compatibility (no config file) - code verified

---

## Phase A6: Documentation

### A6.1: Update README
- [ ] Document config file format
- [ ] Document --init-config workflow
- [ ] Document --config flag
- [ ] Add example config.yaml

### A6.2: Update CHECKLIST.md
- [x] Add Phase A section with completed tasks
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
| `config.go` | ~130 | 0 (new file) |
| `config_test.go` | ~120 | 0 (new file) |
| `analyze.go` | ~170 | 0 |
| `analyze_test.go` | ~180 | 0 (new file) |
| `main.go` | ~180 | ~20 |
| `go.mod` | ~1 | 0 |
| Total | ~781 | ~20 |

---

## Implementation Complete

All core functionality for energy-aware scene switching has been implemented:

1. **Config Infrastructure** - YAML config loading/validation with `config.go`
2. **Init-Config Command** - `--init-config` generates starter config from LedFx scenes
3. **Energy Tracking** - `EnergyTracker` in `analyze.go` with state machine
4. **Main Loop Integration** - `runWithConfig()` with energy-aware scene switching
5. **Testing** - 17 unit tests passing in `config_test.go` and `analyze_test.go`

### Quick Start
```bash
# Generate config from LedFx scenes
./auto-ledfx --init-config --host http://localhost:8888

# Edit config.yaml to categorize your scenes

# Run with energy-aware switching
./auto-ledfx --config config.yaml

# Test energy detection
./auto-ledfx --test-energy
```
