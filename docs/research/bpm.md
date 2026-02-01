# benjojo/bpm

**Repo**: https://github.com/benjojo/bpm
**Language**: Go
**Relevance**: MEDIUM - Simple BPM detection, good streaming patterns

## Purpose

Go library and CLI for detecting beats-per-minute in audio. Port of Mark Hills' bpm-tools. Works on raw PCM audio piped from ffmpeg/sox.

## Key Architecture

```
PCM Float32 Input → Energy Metering → Autodifference Search → BPM Output
```

### Algorithm: Autodifference

Rather than FFT, uses statistical autodifference:
1. Convert audio to "metered energy" signal
2. Search BPM range (e.g., 60-180 BPM)
3. For each candidate BPM, measure how well beat offsets align
4. Select BPM with best alignment score

## Key Code Ideas

### Energy Metering with Asymmetric Decay
Source: [bpm.go](https://github.com/benjojo/bpm/blob/master/bpm.go)

```go
// Pseudo-code of pattern
if z > v {
    v += (z - v) / 8   // Fast attack (1/8)
} else {
    v -= (v - z) / 512 // Slow release (1/512)
}
```

**Lesson**: Asymmetric envelope following. Fast attack captures transients, slow release maintains overall level. Critical for beat detection.

### Progressive Streaming via Channels
Source: [bpm.go](https://github.com/benjojo/bpm/blob/master/bpm.go)

```go
func ProgressivelyReadFloatArray(r io.Reader, out chan<- float64) error {
    // Read chunks, send to channel progressively
    // Enables real-time processing without buffering entire file
}
```

**Lesson**: Use channels for streaming audio data. Decouple I/O from processing.

### Randomized Sampling for Robustness

```go
// Sample multiple random positions per BPM candidate
// Average results to reduce systematic bias
```

**Lesson**: Random sampling reduces artifacts from periodic interference.

### Boundary-Safe Sample Access

```go
func sample(off int) float64 {
    if off < 0 || off >= len(energy) {
        return 0  // Safe default
    }
    return energy[off]
}
```

**Lesson**: Always bounds-check array access in signal processing.

### Autodifference Scoring

```go
// Beat positions weighted positively
offsets := []int{1, 2, 4, 8, 16, 32}  // powers of 2
for _, off := range offsets {
    diff += sample(beat+off) * (1.0/float64(off))
    diff += sample(beat-off) * (1.0/float64(off))
}

// Non-beat positions weighted negatively
diff -= sample(beat + interval/4)
diff -= sample(beat + interval/2)
```

**Lesson**: Score beats by correlation at expected positions, penalize at non-beat positions.

## Constants

```go
const RATE = 44100      // Sample rate
const INTERVAL = 128    // Samples per energy bucket (~2.9ms)
```

## Applicable Patterns for auto-ledfx

1. **Channel-based streaming**: Process audio without full buffering
2. **Asymmetric envelope**: Fast attack, slow release for energy tracking
3. **Boundary safety**: Always check array bounds
4. **Library/CLI separation**: `bpm.go` for logic, `cmd/` for CLI

## Limitations

- BPM only, no beat timing
- Requires full audio scan for result
- No onset detection

## Adaptations Needed

For scene switching, need beat timing not just BPM. But energy metering pattern is useful for buildup detection.
