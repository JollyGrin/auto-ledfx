NOTE! Context recovery: Each phase references specific docs. When resuming, read PLAN.md → SKILLS.md → CHECKLIST.md → relevant research doc.

# MVP Checklist: auto-ledfx

## Architecture Overview

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   malgo     │────▶│  Analyzer   │────▶│   Events    │────▶│   LedFx     │
│  (capture)  │     │ (spectral   │     │  (channel)  │     │   (REST)    │
│             │     │   flux)     │     │             │     │             │
└─────────────┘     └─────────────┘     └─────────────┘     └─────────────┘
     44.1kHz            FFT              beat events         PUT /api/scenes
     1024 frames        onset detect     throttled
```

**Files**: 4 total

- `main.go` - CLI entry, wiring
- `audio.go` - capture via malgo
- `analyze.go` - FFT, spectral flux, onset detection
- `ledfx.go` - REST API client

---

## Phase 1: Project Setup ✓

**Goal**: Compilable Go project with dependencies

### Tasks

- [x] `go mod init auto-ledfx`
- [x] Add dependencies:
  - `github.com/gen2brain/malgo` (audio capture)
  - `github.com/madelynnblue/go-dsp/fft` (FFT) - note: transferred from mjibson
  - `github.com/madelynnblue/go-dsp/window` (Hann window)
- [x] Create `main.go` with placeholder main()
- [x] Verify: `go build` succeeds

### Reference

- `docs/research/awesome-go-audio.md` - dependency choices

---

## Phase 2: LedFx Client ✓

**Goal**: Can list and switch scenes via API

### Tasks

- [x] Create `ledfx.go`
- [x] Implement `ListScenes() ([]Scene, error)`
  - GET `http://localhost:8888/api/scenes`
- [x] Implement `ActivateScene(id string) error`
  - PUT `http://localhost:8888/api/scenes` with `{"id": "...", "action": "activate"}`
- [x] Test manually: `./auto-ledfx --list-scenes` and `./auto-ledfx --activate <id>`

### API Shape

```go
type Client struct {
    BaseURL string
    http    *http.Client
}

type Scene struct {
    ID   string
    Name string
}

func NewClient(baseURL string) *Client
func (c *Client) ListScenes() ([]Scene, error)
func (c *Client) ActivateScene(id string) error
```

### Reference

- `PLAN.md` lines 15-19 - API endpoints

---

## Phase 3: Audio Capture ✓

**Goal**: Receive audio frames from system input

### Tasks

- [x] Create `audio.go`
- [x] Implement device enumeration (`--list-devices`)
- [x] Implement capture loop with callback
- [x] Send frames to channel as `[]float32`
- [x] Test: `./auto-ledfx --test-audio` prints frame count

### API Shape

```go
type AudioConfig struct {
    SampleRate uint32  // 44100
    FrameSize  uint32  // 1024
    DeviceID   *string // nil = default
}

func StartCapture(ctx context.Context, cfg AudioConfig) (<-chan []float32, error)
```

### Reference

- `docs/research/awesome-go-audio.md` - malgo callback pattern
- `SKILLS.md` section 4 - Audio I/O Patterns

---

## Phase 4: Onset Detection ✓

**Goal**: Detect beats from audio frames

### Tasks

- [x] Create `analyze.go`
- [x] Implement Hann windowing
- [x] Implement spectral flux (half-wave rectified)
- [x] Implement adaptive threshold
- [x] Output: OnsetEvent from Process method
- [x] Test: `./auto-ledfx --test-onset` prints BEAT on detection

### API Shape

```go
type Analyzer struct {
    prevSpectrum []float64
    threshold    *AdaptiveThreshold
}

type OnsetEvent struct {
    Time       time.Time
    Strength   float64
}

func NewAnalyzer() *Analyzer
func (a *Analyzer) Process(frame []float32) *OnsetEvent
```

### Algorithm (from SKILLS.md)

```go
// 1. Window
windowed := window.Hann(frame)

// 2. FFT
spectrum := fft.FFTReal(windowed)
magnitudes := toMagnitudes(spectrum)

// 3. Spectral flux (half-wave rectified)
flux := 0.0
for i, mag := range magnitudes {
    diff := mag - a.prevSpectrum[i]
    if diff > 0 {
        flux += diff
    }
}
a.prevSpectrum = magnitudes

// 4. Adaptive threshold
if a.threshold.Exceeds(flux) {
    return &OnsetEvent{Time: time.Now(), Strength: flux}
}
return nil
```

### Reference

- `SKILLS.md` section 2 - Algorithm Patterns
- `docs/research/beat-and-tempo-tracking.md` - spectral flux details

---

## Phase 5: Wire It Together ✓

**Goal**: Working MVP that switches scenes on beats

### Tasks

- [x] In `main.go`:
  - Parse flags: `--host`, `--sensitivity`, `--throttle`, `--scenes`
  - Start audio capture
  - Create analyzer
  - Connect to LedFx, get 2 scene IDs (auto-detect or via --scenes)
  - On onset: alternate between scenes
  - Throttle: min 2 seconds between switches (configurable)
- [ ] Test with actual music and LedFx running (Phase 6)

### Main Loop

```go
func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
    defer cancel()

    client := ledfx.NewClient(*host)
    scenes, _ := client.ListScenes()
    sceneIDs := []string{scenes[0].ID, scenes[1].ID}
    currentScene := 0

    frames, _ := audio.StartCapture(ctx, audio.DefaultConfig())
    analyzer := analyze.NewAnalyzer()

    var lastSwitch time.Time
    for frame := range frames {
        if onset := analyzer.Process(frame); onset != nil {
            if time.Since(lastSwitch) > 2*time.Second {
                client.ActivateScene(sceneIDs[currentScene])
                currentScene = (currentScene + 1) % len(sceneIDs)
                lastSwitch = time.Now()
                fmt.Println("SWITCH:", sceneIDs[currentScene])
            }
        }
    }
}
```

### Reference

- `SKILLS.md` section 5 - MVP Development Skills
- `PLAN.md` - full context

---

## Phase 6: Test & Tune

**Goal**: Actually works with your setup

### Tasks

- [x] Run with LedFx active
- [x] Verify scene switches happen
- [ ] Tune sensitivity if needed (--sensitivity flag)
- [x] Test with different music
- [ ] Note what's missing for next iteration

### Success Criteria

- Scenes alternate on bass hits
- No crashes
- Responsive (< 100ms from beat to switch)

---

## Context Recovery

When resuming work, read these files in order:

1. `PLAN.md` - project goal and architecture
2. `SKILLS.md` - implementation patterns
3. `CHECKLIST.md` - current progress (this file)
4. Relevant `docs/research/*.md` for current phase

---

## Post-MVP Enhancements (DO NOT START YET)

After MVP works:

- [ ] Config file (YAML)
- [ ] Device selection UI
- [ ] Buildup detection (rising energy, low bass)
- [ ] Bass drop detection
- [ ] More scene rules (not just alternation)
- [ ] Tempo tracking
- [ ] Web UI for monitoring

---

## File Structure (Final)

```
auto-ledfx/
├── main.go           # CLI entry
├── audio.go          # malgo capture
├── analyze.go        # FFT + onset detection
├── ledfx.go          # REST client
├── go.mod
├── go.sum
├── PLAN.md           # Project overview
├── SKILLS.md         # Implementation patterns
├── CHECKLIST.md      # This file
└── docs/
    └── research/     # Reference material
        ├── beattrack.md
        ├── bpm.md
        ├── awesome-go-audio.md
        ├── beatnet.md
        ├── beat-detector-rust.md
        ├── beat-and-tempo-tracking.md
        └── beat-this.md
```
