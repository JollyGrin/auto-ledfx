# auto-ledfx

Audio-reactive scene controller for LedFx. Listens to audio input, detects beats using spectral flux analysis, and automatically switches LedFx scenes on the beat.

## Requirements

- Go 1.21+
- LedFx running (default: http://localhost:8888)
- Audio input device (same one LedFx uses)

## Build

```bash
go build
```

## Usage

### Test Commands (no LedFx required)

```bash
# List available audio capture devices
./auto-ledfx --list-devices

# Test audio capture (shows frames/sec)
./auto-ledfx --test-audio

# Test beat detection (prints BEAT on each detection)
./auto-ledfx --test-onset
./auto-ledfx --test-onset --sensitivity 0.7  # more sensitive
```

### LedFx Commands

```bash
# List available scenes
./auto-ledfx --list-scenes

# Manually activate a scene
./auto-ledfx --activate <scene-id>
```

### Run (main mode)

```bash
# Auto-detect first 2 scenes and alternate on beats
./auto-ledfx

# Specify which scenes to alternate
./auto-ledfx --scenes "scene1,scene2,scene3"

# Adjust sensitivity (0.0 = less sensitive, 1.0 = more sensitive)
./auto-ledfx --sensitivity 0.7

# Adjust minimum time between scene switches
./auto-ledfx --throttle 1s

# Connect to LedFx on different host
./auto-ledfx --host http://192.168.1.100:8888
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--host` | `http://localhost:8888` | LedFx host URL |
| `--sensitivity` | `0.5` | Detection sensitivity (0.0-1.0) |
| `--throttle` | `2s` | Minimum time between scene switches |
| `--scenes` | (auto) | Comma-separated scene IDs to alternate |
| `--list-devices` | | List audio capture devices and exit |
| `--list-scenes` | | List available LedFx scenes and exit |
| `--activate` | | Activate a scene by ID and exit |
| `--test-audio` | | Test audio capture |
| `--test-onset` | | Test beat detection |

## How It Works

1. Captures audio from the default input device at 44.1kHz
2. Processes audio in 1024-sample frames (~23ms)
3. Applies Hann window and computes FFT
4. Calculates spectral flux (change in frequency energy)
5. Uses adaptive threshold to detect onsets (beats)
6. On beat detection, switches to next scene via LedFx REST API
7. Throttles switches to prevent rapid flickering

## Tuning

- **Too many false detections**: Lower sensitivity (`--sensitivity 0.3`)
- **Missing beats**: Raise sensitivity (`--sensitivity 0.8`)
- **Switches too fast**: Increase throttle (`--throttle 3s`)
- **Want faster response**: Decrease throttle (`--throttle 500ms`)
