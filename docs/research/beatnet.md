# mjhydri/BeatNet

**Repo**: https://github.com/mjhydri/BeatNet
**Language**: Python
**Relevance**: MEDIUM - State-of-the-art algorithms, not directly portable

## Purpose

State-of-the-art joint music beat, downbeat, tempo, and meter tracking. Supports both real-time (streaming from mic) and offline processing.

## Architecture

```
Audio → Resampling (22050 Hz) → Feature Extraction → CRNN → Inference (PF/DBN) → Beats
```

### Components

1. **Feature Extraction**: Via Librosa (spectrograms)
2. **CRNN**: Convolutional Recurrent Neural Network for activation
3. **Inference**: Particle Filtering (online) or DBN (offline)

## Operational Modes

| Mode | Description | Latency |
|------|-------------|---------|
| Streaming | From microphone | Real-time |
| Real-time | File at playback speed | Playback rate |
| Online | Faster than real-time, same results | Low |
| Offline | Batch processing with DBN | None |

## Key Insights for Go Implementation

### 1. Causal vs Non-Causal Processing

**Particle Filtering** enables causal (online) processing:
- No future lookahead required
- Frame-by-frame processing
- Suitable for real-time

**DBN** requires full sequence (offline only)

**Lesson**: For real-time, use causal algorithms only. Avoid anything needing future data.

### 2. Threading for Inference

Original implementation offers threading option:
- CPU-intensive inference should be decoupled from audio I/O
- Prevents audio dropouts

**Lesson**: Use goroutines to separate audio capture from beat detection.

### 3. Audio Preprocessing

- Automatic resampling to 22050 Hz mono
- Handle sample rate conversion upfront

**Lesson**: Standardize sample rate early in pipeline.

### 4. State Accumulation

Online mode maintains state efficiently:
- Tempo estimate persists across frames
- Beat phase tracks position in measure

**Lesson**: Maintain running state between frames; don't re-analyze from scratch.

## Particle Filtering Concept

For tracking beat phase and tempo:

```
particles = [(phase, tempo, weight), ...]

for each audio frame:
    # Predict: Advance each particle by one frame
    for p in particles:
        p.phase += frame_duration * p.tempo
        p.phase %= beat_period

    # Update: Reweight by onset likelihood
    onset_strength = compute_onset(frame)
    for p in particles:
        if p.phase near beat:
            p.weight *= onset_strength

    # Resample: Favor high-weight particles
    particles = resample(particles)

    # Output: Weighted average
    estimated_tempo = weighted_mean(particles.tempo)
```

**Lesson**: Particle filtering tracks multiple hypotheses, robust to noise.

## Applicable Patterns for auto-ledfx

1. **Goroutine separation**: Audio I/O and analysis in separate goroutines
2. **Causal processing**: Use algorithms that don't need future data
3. **State persistence**: Track tempo/phase across frames
4. **Preprocessing**: Normalize sample rate and channels upfront

## Why Not Directly Use

- Python/PyTorch dependency
- Complex ML model not easily ported
- Overkill for MVP

## Simpler Alternative

For MVP, use spectral flux onset detection:
- No ML required
- Causal
- Fast

Add particle filtering or ML later if basic approach insufficient.
