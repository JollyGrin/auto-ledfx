# CPJKU/beat_this

**Repo**: https://github.com/CPJKU/beat_this
**Language**: Python
**Relevance**: LOW - Academic reference, not practical for Go

## Purpose

ISMIR 2024 paper implementation: "Accurate Beat Tracking Without DBN Postprocessing". State-of-the-art accuracy for beat/downbeat detection.

## Architecture

```
Audio → Spectrogram (22kHz mono) → Transformer (RoFormer) → Beat/Downbeat Logits
```

## Key Technical Insights

### Shift-Invariant Loss

Traditional beat tracking penalizes predictions that are "early" or "late" by even a few milliseconds. This paper introduces a loss function tolerant to small temporal shifts.

**Lesson**: Beat timing has inherent ambiguity. Don't over-penalize small offsets.

### No DBN Required

Previous SOTA used Dynamic Bayesian Networks for post-processing. This approach achieves better accuracy without DBN, using end-to-end learning.

**Lesson**: Simpler pipelines can outperform complex multi-stage systems.

### Spectrogram Input

```
22 kHz mono audio → Spectrogram → Model
```

Not raw audio waveforms.

**Lesson**: Frequency-domain features (spectrograms, FFT) are proven effective for beat tracking.

### Training Data Diversity

Trained on 16 musical datasets spanning genres.

**Lesson**: Test with diverse audio. Genre-specific tuning may be needed.

## What We Can Learn

### 1. Spectrogram-Based Features Work

Even this cutting-edge model uses spectrograms, not raw audio. Validates our plan to use FFT.

### 2. Tempo Range Matters

Model performance varies by tempo. Edge cases (very slow/fast) are harder.

### 3. Downbeat != Beat

Downbeats (first beat of measure) are harder to detect than beats. For scene switching, beats alone may suffice.

## Not Applicable for MVP

- Requires PyTorch, large model
- Training data/weights not easily portable
- Overkill for scene switching

## When to Revisit

If simple spectral flux doesn't work well enough:
1. Try improving threshold tuning first
2. Consider simpler ML (e.g., small CNN on spectrogram)
3. Only then consider heavy models like this

## Summary

Academic reference showing that:
- FFT/spectrogram features are state-of-art
- Beat detection is a solved problem given enough compute
- For MVP, simpler approaches should suffice
