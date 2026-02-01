# phip1611/beat-detector

**Repo**: https://github.com/phip1611/beat-detector
**Language**: Rust
**Relevance**: MEDIUM - Callback patterns, lightweight design

## Purpose

Rust library for real-time beat detection in live audio streams. Designed for lightweight embedded use (`no_std` compatible).

## Architecture

```
Audio Input → Strategy (Lowpass/Spectrum) → Beat Detection → Callback
```

## Key Code Ideas

### Strategy Pattern for Detection Algorithms

```rust
enum StrategyKind {
    SimpleLowpassFilter,
    SpectrumAnalysis,
}
```

**Lesson**: Support multiple detection strategies. Start with simple, add sophisticated later.

### Callback-Based Event Handling

```rust
let on_beat = |info: BeatInfo| {
    println!("Beat at {:?}ms", info.timestamp);
};

beat_detector::record::start_detection(device, strategy, on_beat);
```

**Go equivalent**:
```go
type BeatCallback func(info BeatInfo)

func StartDetection(device Device, strategy Strategy, onBeat BeatCallback) {
    // ...
    if beatDetected {
        onBeat(BeatInfo{Timestamp: time.Now()})
    }
}
```

**Lesson**: Decouple detection from action via callbacks/channels.

### Thread-Safe Shutdown

```rust
let stop_flag = Arc::new(AtomicBool::new(false));

// In main thread
stop_flag.store(true, Ordering::SeqCst);
```

**Go equivalent**:
```go
stop := make(chan struct{})

// In main
close(stop)

// In goroutine
select {
case <-stop:
    return
default:
    // continue processing
}
```

**Lesson**: Use atomic/channel for graceful shutdown across threads.

### Performance Characteristics

| Platform | Processing Time |
|----------|----------------|
| Intel i5 | 0.05ms |
| Raspberry Pi | 0.5ms |

**Lesson**: Beat detection can be very fast. Don't over-optimize prematurely.

## Spectrum Analysis Strategy

The spectrum-based approach:
1. Compute FFT of audio frame
2. Analyze energy in frequency bands
3. Compare to running average
4. Trigger beat if energy exceeds threshold

Works well for:
- Consistent rhythm patterns
- Clear bass/drums

Struggles with:
- Complex, fast-paced music
- Irregular rhythms

## Input Requirements

- 44.1 kHz or 48 kHz sampling
- 16-bit depth
- Mono preferred

## Applicable Patterns for auto-ledfx

1. **Strategy pattern**: Multiple detection algorithms behind interface
2. **Callback-based events**: Decouple detection from scene switching
3. **Graceful shutdown**: Channel-based stop signal
4. **Lightweight design**: Minimal dependencies

## Go Translation

```go
type Strategy interface {
    Process(samples []float32) (bool, float64)  // beat detected, confidence
}

type SpectrumStrategy struct {
    prevEnergy float64
    threshold  float64
}

func (s *SpectrumStrategy) Process(samples []float32) (bool, float64) {
    spectrum := fft.FFTReal(samples)
    energy := computeBandEnergy(spectrum, 20, 200)  // bass band

    delta := energy - s.prevEnergy
    s.prevEnergy = energy

    if delta > s.threshold {
        return true, delta
    }
    return false, 0
}
```

## Why Useful

- Demonstrates minimal viable beat detection
- Clean architecture for extensibility
- Performance benchmarks set expectations
