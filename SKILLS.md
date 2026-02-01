# Skills: Best Practices for auto-ledfx

Distilled from research on 7 open-source audio analysis projects. These are the patterns that work.

## 1. Architecture Patterns

### Opaque Handle with Clean Interface
*From: Beat-and-Tempo-Tracking*

Hide internals, expose simple API:

```go
type Tracker struct {
    // private fields
}

func NewTracker(cfg Config) *Tracker
func (t *Tracker) Process(samples []float32)
func (t *Tracker) SetOnsetCallback(fn func(int64))
func (t *Tracker) Close()
```

### Pipeline Processing
*From: beattrack, Beat-and-Tempo-Tracking*

Clear stages from input to output:

```
Audio Capture → Windowing → FFT → Feature Extraction → Detection → Events
```

Each stage is a function. Compose them:

```go
func processFrame(samples []float32) *BeatEvent {
    windowed := applyWindow(samples)
    spectrum := fft.FFTReal(windowed)
    flux := computeSpectralFlux(spectrum)
    if flux > threshold {
        return &BeatEvent{Time: time.Now()}
    }
    return nil
}
```

### Goroutine Separation
*From: BeatNet, beat-detector*

Separate concerns into goroutines:

```go
// Audio I/O goroutine - never blocks
go func() {
    for samples := range audioIn {
        framesChan <- samples
    }
}()

// Analysis goroutine - CPU intensive
go func() {
    for frame := range framesChan {
        if beat := analyze(frame); beat != nil {
            beatsChan <- beat
        }
    }
}()

// Action goroutine - API calls
go func() {
    for beat := range beatsChan {
        switchScene(beat)
    }
}()
```

### Callback/Channel Pattern
*From: Beat-and-Tempo-Tracking, beat-detector*

Events via channels (Go's callbacks):

```go
type Tracker struct {
    onsets chan int64  // sample timestamps
    beats  chan int64
}

// Consumer chooses what to listen to
for {
    select {
    case onset := <-tracker.onsets:
        // handle onset
    case beat := <-tracker.beats:
        // handle beat
    }
}
```

## 2. Algorithm Patterns

### Spectral Flux for Onset Detection
*From: Beat-and-Tempo-Tracking, PLAN.md*

The proven approach:

```go
func computeSpectralFlux(current, previous []float64) float64 {
    var flux float64
    for i := range current {
        diff := current[i] - previous[i]
        if diff > 0 {  // Only increases (half-wave rectification)
            flux += diff
        }
    }
    return flux
}
```

### Asymmetric Envelope Following
*From: benjojo/bpm*

Fast attack, slow release for energy tracking:

```go
func (e *EnvelopeFollower) Process(sample float64) float64 {
    if sample > e.value {
        e.value += (sample - e.value) * e.attack  // e.g., 0.125 (1/8)
    } else {
        e.value += (sample - e.value) * e.release // e.g., 0.002 (1/512)
    }
    return e.value
}
```

### Adaptive Threshold
*From: Beat-and-Tempo-Tracking*

Don't use fixed threshold. Track running average:

```go
type AdaptiveThreshold struct {
    average float64
    alpha   float64  // smoothing factor, e.g., 0.1
    mult    float64  // threshold multiplier, e.g., 1.5
}

func (t *AdaptiveThreshold) Update(value float64) bool {
    isAbove := value > t.average * t.mult
    t.average = t.alpha*value + (1-t.alpha)*t.average
    return isAbove
}
```

### State Persistence Across Frames
*From: BeatNet*

Don't re-analyze from scratch each frame:

```go
type Analyzer struct {
    prevSpectrum []float64   // previous FFT result
    tempoHistory []float64   // recent tempo estimates
    energyBuffer []float64   // rolling energy window
    phase        float64     // beat phase (0-1)
}

func (a *Analyzer) ProcessFrame(samples []float32) {
    spectrum := fft.FFTReal(samples)
    flux := computeSpectralFlux(spectrum, a.prevSpectrum)
    a.prevSpectrum = spectrum
    // ... use accumulated state
}
```

## 3. Configuration Patterns

### Single Tunable Parameter for MVP
*From: beattrack*

Start with one well-chosen knob:

```go
type Config struct {
    Sensitivity float64  // 0.0 (less sensitive) to 1.0 (more sensitive)
}
```

Internally, map to thresholds:

```go
threshold := 0.5 + (1-cfg.Sensitivity)*1.0  // maps 0-1 to 1.5-0.5
```

### Sensible Defaults
*From: Beat-and-Tempo-Tracking*

Work out of box:

```go
func DefaultConfig() Config {
    return Config{
        SampleRate:  44100,
        FrameSize:   1024,
        MinTempo:    60,
        MaxTempo:    180,
        Sensitivity: 0.5,
    }
}
```

### Symmetrical Getters/Setters
*From: Beat-and-Tempo-Tracking*

Every parameter readable and writable for debugging:

```go
func (t *Tracker) SetSensitivity(s float64) { t.sensitivity = s }
func (t *Tracker) Sensitivity() float64     { return t.sensitivity }
func (t *Tracker) Tempo() float64           { return t.currentTempo }
func (t *Tracker) TempoCertainty() float64  { return t.certainty }
```

## 4. Audio I/O Patterns

### Use malgo or portaudio
*From: awesome-go research*

```go
// malgo (simpler)
deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
deviceConfig.Capture.Format = malgo.FormatF32
deviceConfig.Capture.Channels = 1
deviceConfig.SampleRate = 44100
deviceConfig.PeriodSizeInFrames = 1024

// Callback receives raw bytes
onData := func(_, input []byte, frameCount uint32) {
    samples := bytesToFloat32(input)
    framesChan <- samples
}
```

### Standardize Input Early
*From: BeatNet*

Convert to consistent format immediately:

```go
// Always work with:
// - 44100 Hz (or 22050 Hz)
// - Mono
// - float32 normalized to [-1, 1]

func normalizeInput(raw []byte, format SampleFormat) []float32 {
    switch format {
    case FormatS16:
        return int16ToFloat32(raw)
    case FormatF32:
        return bytesToFloat32(raw)
    }
}
```

### Graceful Shutdown
*From: beat-detector*

Clean stop via channel:

```go
func (t *Tracker) Run(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case frame := <-t.frames:
            t.process(frame)
        }
    }
}
```

## 5. MVP Development Skills

### Defer Complexity
*From: RESEARCH_PLAN.md, validated by research*

**Do First (MVP)**:
- Audio capture with malgo
- Basic spectral flux onset detection
- Scene switching on onset
- Single sensitivity parameter
- Hard-coded 2-3 scenes to alternate

**Defer**:
- Tempo tracking (not needed for scene alternation)
- Beat prediction (onset is enough)
- Buildup detection (add after basics work)
- ML-based detection (BeatNet, beat_this)
- Configuration file (use flags first)
- Multiple detection strategies

### Test with Diverse Audio
*From: beat_this, beat-detector*

Detection quality varies by genre:
- Start with bass-heavy electronic (easiest)
- Test with acoustic/jazz (harder)
- Don't tune only for your favorite music

### Boundary Safety
*From: benjojo/bpm*

Always bounds-check:

```go
func safeGet(slice []float64, index int) float64 {
    if index < 0 || index >= len(slice) {
        return 0
    }
    return slice[index]
}
```

### Timing Metrics
*From: beattrack*

Know your performance:

```go
start := time.Now()
result := analyze(frame)
elapsed := time.Since(start)
if elapsed > frameDuration {
    log.Warn("analysis slower than real-time", "elapsed", elapsed)
}
```

## 6. What NOT to Do

### Don't Over-Engineer Detection
*From: All research*

Simple spectral flux works. Don't implement:
- Particle filtering (yet)
- Neural networks (yet)
- Wavelet transforms (FFT is fine)
- Multiple algorithm strategies (yet)

### Don't Pre-optimize
*From: beat-detector benchmarks*

Beat detection takes <1ms on consumer hardware. Focus on correctness first.

### Don't Buffer Entire Audio
*From: benjojo/bpm*

Stream through channels. Never accumulate unbounded data.

### Don't Fight the Tempo
*From: Beat-and-Tempo-Tracking*

Use histogram smoothing if tracking tempo. Don't let it jump every frame.

## Summary: MVP Implementation Order

1. **Audio Capture**: malgo callback → channel
2. **Frame Processing**: Window → FFT → Spectral Flux
3. **Detection**: Adaptive threshold on flux
4. **Events**: Send to channel on detection
5. **Action**: Switch scene via LedFx API
6. **Throttle**: Min 2s between switches

Total: ~500 lines of focused Go code.
