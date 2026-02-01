# PRD: Energy-Aware Scene Switching

## Overview

Extend auto-ledfx to switch scenes based on audio energy levels, mimicking how human operators control lights during DJ sets. Instead of just alternating scenes on every beat, the system will detect musical structure (buildups vs drops) and select appropriate scene categories.

## Problem Statement

The current MVP alternates between scenes on every detected beat with a fixed throttle. This produces robotic, predictable behavior that doesn't match how human operators work:

- Human operators switch to non-reactive (ambient) scenes during low-energy buildups
- Human operators switch to audio-reactive scenes when the drop hits
- Timing varies based on musical context, not fixed intervals

## Goals

1. Detect energy levels in real-time (low/medium/high)
2. Map energy states to scene categories (ambient/reactive)
3. Switch scene categories when energy state changes
4. Maintain beat-based alternation within the reactive category during high-energy sections
5. Provide a config file for users to tag their scenes by category

## Non-Goals (Deferred)

- Tempo/BPM detection
- Bar/downbeat alignment
- Bass-specific frequency analysis
- Buildup prediction (just react to current state)
- Web UI
- Automatic scene tagging

## User Stories

### US1: Config File Setup
As a user, I want to create a config file that tags my LedFx scenes as "reactive" or "ambient" so the system knows which scenes to use in different energy states.

### US2: Config Generation Helper
As a user, I want a command that generates a starter config file listing all my LedFx scenes, so I don't have to manually look up scene IDs.

### US3: Energy-Aware Operation
As a user, I want the system to automatically switch to ambient scenes during buildups and reactive scenes during drops, so my lights match the music's energy.

### US4: Beat Alternation in High Energy
As a user, I want scenes to still alternate on beats during high-energy sections, so there's visual variety during drops.

## Technical Design

### Config File Format (`config.yaml`)

```yaml
ledfx:
  host: "http://localhost:8888"

detection:
  sensitivity: 0.5           # 0.0-1.0, onset detection sensitivity
  throttle: 2s               # min time between scene switches
  energy_window: 5s          # rolling window for energy calculation
  energy_low_threshold: 0.3  # below this = LOW state
  energy_high_threshold: 0.7 # above this = HIGH state

scenes:
  reactive:                  # used during HIGH energy
    - scene-id-1
    - scene-id-2
  ambient:                   # used during LOW energy
    - scene-id-3
  flash:                     # reserved for future use
    - scene-id-4
```

### Energy Tracking Algorithm

1. **Rolling RMS Window**: Maintain circular buffer of RMS values (5 seconds of frames)
2. **Asymmetric Envelope**: Fast attack (1/8), slow release (1/512) for smooth tracking
3. **State Machine**: LOW → MEDIUM → HIGH with 10% hysteresis to prevent flapping
4. **Continuous Calibration**: Track min/max energy with slow adaptation (alpha=0.001). Scale energy to 0.0-1.0 range based on continuously updated calibration range.

### State Transitions

```
Energy rises above high_threshold → State = HIGH → Pick from reactive scenes
Energy falls below low_threshold  → State = LOW  → Pick from ambient scenes
Energy between thresholds         → State = MEDIUM → Keep current scene
```

### Scene Selection Logic

```
On energy state change to LOW:
  → Pick random scene from ambient list
  → Reset beat alternation index

On energy state change to HIGH:
  → Pick first scene from reactive list
  → Enable beat alternation

On beat detected (while in HIGH state):
  → If throttle elapsed: alternate to next reactive scene
```

## Files to Create/Modify

| File | Action | Description |
|------|--------|-------------|
| `config.go` | Create | YAML parsing, Config struct, LoadConfig(), DefaultConfig() |
| `analyze.go` | Modify | Add EnergyTracker, EnergyState, rolling RMS buffer |
| `main.go` | Modify | Load config, energy-aware main loop, --config and --init-config flags |
| `go.mod` | Modify | Add gopkg.in/yaml.v3 dependency |

## CLI Interface Changes

### New Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--config` | string | `./config.yaml` | Path to config file |
| `--init-config` | bool | false | Generate starter config and exit |
| `--test-energy` | bool | false | Test energy tracking (print levels and state) |

### Behavior Changes

- If `--config` provided and file exists: use config file settings
- If `--config` provided but file missing: error with helpful message
- If no `--config`: fall back to current CLI flag behavior (backwards compatible)
- `--init-config`: query LedFx, generate config.yaml, exit

## Testing Plan

1. **Unit Tests**
   - EnergyTracker: verify state transitions at thresholds
   - Config parsing: valid YAML, missing fields, invalid values

2. **Integration Tests**
   - `--init-config` generates valid YAML with real scene IDs
   - Config loads and scenes are validated against LedFx

3. **Manual Testing**
   - Play music with clear buildup/drop structure
   - Verify ambient scenes during quiet parts
   - Verify reactive scenes during loud parts
   - Verify beat alternation during drops

## Success Metrics

- Scenes change category within 1 second of energy state change
- No crashes or memory leaks during extended operation
- Config file is human-readable and editable
- Backwards compatible with existing CLI usage

## Design Decisions (Resolved)

1. **Energy normalization**: Auto-calibrate. Track min/max over time, scale energy to 0-1 range automatically.
2. **Hysteresis**: 10% buffer between thresholds to prevent state flapping.
3. **MEDIUM state behavior**: Keep current scene. Don't switch during MEDIUM state.
4. **Flash scenes**: Reserved for future implementation.
5. **Config location**: Default to `./config.yaml` (current working directory).
6. **Missing scenes**: Error and exit if scene ID in config doesn't exist in LedFx. Strict validation.
7. **Auto-calibration**: Continuous adaptation. Min/max levels slowly adjust over time (no fixed warmup).
8. **Debug mode**: Add `--test-energy` flag to visualize energy levels in real-time.

## Dependencies

- `gopkg.in/yaml.v3` - YAML parsing
- Existing: `malgo`, `go-dsp/fft`, `go-dsp/window`

## Rollout Plan

1. Implement config.go with YAML parsing
2. Add --init-config command
3. Add EnergyTracker to analyze.go
4. Modify main.go for energy-aware loop
5. Test with real music
6. Document in README
