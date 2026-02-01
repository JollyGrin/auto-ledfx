# michaelkrzyzaniak/Beat-and-Tempo-Tracking

**Repo**: https://github.com/michaelkrzyzaniak/Beat-and-Tempo-Tracking
**Language**: C
**Relevance**: HIGH - Best API design, comprehensive algorithms

## Purpose

ANSI C library for real-time onset detection, tempo estimation, and beat prediction. Zero external dependencies. Designed to "tap its metaphorical foot along with the beat."

## Architecture

```
Audio Frames → Spectral Flux (Onset) → Autocorrelation (Tempo) → Beat Prediction → Callbacks
```

### Three Subsystems

1. **Onset Detection**: Spectral flux with adaptive threshold
2. **Tempo Tracking**: Autocorrelation with histogram voting
3. **Beat Prediction**: Phase-locked loop from tempo

## Key Code Ideas

### Opaque Handle Pattern
Source: [BTT.h](https://github.com/michaelkrzyzaniak/Beat-and-Tempo-Tracking/blob/master/BTT.h)

```c
typedef struct Opaque_BTT_Struct BTT;

BTT* btt_new_default();
BTT* btt_destroy(BTT* self);
```

**Go equivalent**:
```go
type Tracker struct {
    // private fields
}

func NewTracker() *Tracker { ... }
func (t *Tracker) Close() { ... }
```

**Lesson**: Hide implementation details. Expose clean interface.

### Callback Registration with Context

```c
typedef void (*btt_onset_callback_t)(void* self, unsigned long long sample_time);
typedef void (*btt_beat_callback_t)(void* self, unsigned long long sample_time);

void btt_set_onset_tracking_callback(BTT* self,
                                     btt_onset_callback_t callback,
                                     void* callback_self);
```

**Go equivalent**:
```go
type OnsetCallback func(sampleTime int64)
type BeatCallback func(sampleTime int64)

func (t *Tracker) SetOnsetCallback(cb OnsetCallback) { ... }
func (t *Tracker) SetBeatCallback(cb BeatCallback) { ... }
```

**Lesson**: Separate callbacks for different events. Sample-accurate timestamps.

### Tracking Modes

```c
typedef enum {
    BTT_ONSET_TRACKING,
    BTT_ONSET_AND_TEMPO_TRACKING,
    BTT_ONSET_AND_TEMPO_AND_BEAT_TRACKING,
    BTT_TEMPO_LOCKED_BEAT_TRACKING,
    BTT_METRONOME_MODE,
} btt_tracking_mode_t;
```

**Lesson**: Support different complexity levels. Not all apps need full tracking.

### Process Function

```c
void btt_process(BTT* self, dft_sample_t* input, int num_samples);
```

**Lesson**: Simple interface. Push audio frames, get callbacks.

### Symmetrical Getters/Setters

```c
void btt_set_min_tempo(BTT* self, double min_tempo);
double btt_get_min_tempo(BTT* self);

void btt_set_noise_cancellation_threshold(BTT* self, double threshold);
double btt_get_noise_cancellation_threshold(BTT* self);
```

**Lesson**: Every parameter readable and writable. Good for debugging/tuning.

### Sensible Defaults

```c
BTT* btt_new_default();  // Uses good defaults
BTT* btt_new(...);       // Full control
```

**Lesson**: Provide defaults that work out of box.

## Algorithm Details

### Spectral Flux Onset Detection

```
1. Compute windowed DFT
2. For each frequency bin:
   flux += max(0, current_energy - previous_energy)
3. If flux > adaptive_threshold:
   trigger onset callback
```

**Lesson**: Only count increases (rectified flux). Decreases aren't onsets.

### Tempo via Autocorrelation

```
1. Autocorrelate onset signal
2. Find peaks → candidate tempos
3. Cross-correlate with synthetic pulse trains
4. Score via decaying histogram
5. Output highest-scored tempo
```

**Lesson**: Use histogram for stability. Tempo shouldn't jump erratically.

### Log-Gaussian Tempo Prior

```
Weight tempos by log-Gaussian centered on ~120 BPM
```

**Lesson**: Favor moderate tempos. Reduces octave errors (60 vs 120 BPM).

## Configuration Parameters

| Category | Parameters |
|----------|------------|
| Onset | threshold, noise cancellation, normalization |
| Tempo | min/max BPM, autocorrelation exponent, histogram decay |
| Beat | CBSS alpha/eta, prediction adjustment, Gaussian width |
| Latency | onset latency, beat latency |

## Applicable Patterns for auto-ledfx

1. **Opaque struct pattern**: Hide internals, expose methods
2. **Dual callbacks**: Separate onset and beat events
3. **Tracking modes**: Enable/disable features as needed
4. **Sensible defaults**: Work out of box
5. **No allocation after init**: Predictable real-time performance

## Go API Design

```go
type TrackerConfig struct {
    MinTempo        float64  // default: 50
    MaxTempo        float64  // default: 200
    OnsetThreshold  float64  // default: auto
    HistogramDecay  float64  // default: 0.9
}

type Tracker struct {
    config    TrackerConfig
    onOnset   func(sampleTime int64)
    onBeat    func(sampleTime int64)
    // internal state...
}

func NewTracker(cfg TrackerConfig) *Tracker
func (t *Tracker) Process(samples []float32)
func (t *Tracker) SetOnsetCallback(fn func(int64))
func (t *Tracker) SetBeatCallback(fn func(int64))
func (t *Tracker) Tempo() float64
func (t *Tracker) TempoCertainty() float64
func (t *Tracker) Close()
```

## Why This Is The Best Reference

- Pure C, no dependencies → easy to understand algorithms
- Well-documented API → good design patterns
- Real-time proven → production ready concepts
- Callback-based → matches Go's channel patterns
