### Overall Plan

Build a Go CLI app that runs locally, captures audio from the same input as LedFx, analyzes it in real-time for beats/rhythms/buildups, and automates scene switches via LedFx's REST API. Use rules to mimic human control (e.g., alternate scenes on beats, switch to "buildup" scenes when energy rises without bass). Assume LedFx runs on localhost:8888 (adjust as needed).

### Step 1: Setup Go Project

- Init: `go mod init auto-ledfx`
- Dependencies:
  - HTTP client: standard `net/http`
  - Audio capture: `github.com/gordonklaus/portaudio`
  - Audio processing: `github.com/mjibson/go-dsp/fft` for FFT, `github.com/mjibson/go-dsp/dsp` for DSP utils
  - JSON: standard `encoding/json`
- No native Go beat detection lib found; implement simple algorithms using DSP.

### Step 2: Fetch & Manage Scenes

- Poll GET `http://localhost:8888/api/scenes` to list scenes (returns JSON like `{"scenes": {"id1": {...}, "id2": {...}}}`).
- Hardcode or config-file designate scenes (e.g., "bass-heavy", "buildup", "rhythm-alternate").
- To activate: PUT `http://localhost:8888/api/scenes` with body `{"id": "scene_id"}`.

### Step 3: Audio Capture

- Use PortAudio to open stream from same input device as LedFx (query via LedFx API `/api/audio/devices` if needed).
- Capture in chunks (e.g., 1024 samples at 44100 Hz, ~23ms/frame).
- Shared listening won't degrade quality.

### Step 4: Audio Analysis

- Process chunks in loop:
  - Compute FFT for frequency bins.
  - Bass detection: Sum energy in low freq (20-250 Hz); threshold for presence/absence.
  - Rhythm/beat detection: Use spectral flux (diff between consecutive FFT magnitudes) + onset detection (peaks above avg flux). For tempo, autocorrelation on onsets.
  - Buildup detection: Track RMS energy over window (e.g., 5s); if increasing >10% and bass low, flag buildup.
- Libraries handle common patterns; adapt ODF/spectral flux algo (pseudocode: prevFFT, currFFT; flux = sum(max(0, curr - prev)); if flux > thresh, beat).

### Step 5: Automation Logic

- Rules to mimic human:
  - On beat: Alternate between 2-3 rhythm scenes (cycle index on each detected beat).
  - Buildup (rising energy, low bass): Switch to designated buildup scene.
  - Bass drop (sudden high bass after buildup): Switch to bass-heavy scene.
  - Idle (low energy): Default scene.
- Throttle switches (e.g., min 5s between) to avoid flicker.
- Run in goroutines: one for capture/analysis, one for API calls.

### Step 6: Implementation Tips

- Config: YAML file for device, host, scenes, thresholds.
- Error handling: Retry API fails, graceful audio errors.
- Testing: Use sample audio files initially (load via `github.com/hajimehoshi/oto` for sim).
- Extend: Add logging, CLI flags for dry-run.

This achieves autonomous, pattern-based switching. Start with basics (beat alternation), iterate on detection accuracy.
