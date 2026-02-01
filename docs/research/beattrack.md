# goccmack/beattrack

**Repo**: https://github.com/goccmack/beattrack
**Language**: Go
**Relevance**: HIGH - Core beat detection logic in Go

## Purpose

CLI tool for tracking rhythm in WAV files. Designed for synchronizing video playback with music beats, outputting JSON with detected peak timestamps.

## Key Architecture

```
WAV File → DWT (4-level Daubechies-4) → Full-wave Rectification → Normalize → Peak Detection → JSON Output
```

### Processing Pipeline

1. **Read WAV** via `godsp.ReadWavFile()`
2. **Wavelet Transform**: 4-level Discrete Wavelet Transform using Daubechies-4
3. **Feature Extraction**: Absolute coefficients, downsampling, sum across scales
4. **Normalize**: Divide by average to get relative energy
5. **Peak Detection**: Find peaks with configurable minimum separation

### Data Structures

```go
type OutRecord struct {
    FileName        string
    SampleRate      int
    NumChannels     int
    PeakSeparation  int  // ms between peaks
    Peaks           []Peak
}

type Peak struct {
    Offset   int  // sample offset
    MsOffset int  // millisecond offset
}
```

## Key Code Ideas

### Single Tunable Parameter
Source: [main.go](https://github.com/goccmack/beattrack/blob/master/main.go)

Only one parameter: minimum peak separation in milliseconds. This simplicity is intentional - tune one thing rather than exposing every DSP knob.

```go
var peakSepStr = flag.String("s", "250", "Minimum peak separation (ms)")
```

**Lesson**: Start with one well-chosen parameter. Add complexity only when needed.

### Structured JSON Output

Output is machine-readable for downstream integration:

```go
func writeOutput(outRec *OutRecord) {
    bs, err := json.MarshalIndent(outRec, "", "\t")
    // write to file
}
```

**Lesson**: Design for composability. JSON output allows piping to other tools.

### Execution Timing

```go
start := time.Now()
// ... processing ...
fmt.Printf("Done (%.3f s)\n", time.Now().Sub(start).Seconds())
```

**Lesson**: Include timing metrics for performance awareness.

## Dependencies

- `github.com/goccmack/godsp` - Wavelet transform, peak detection
- Standard library for JSON, flags, file I/O

## Applicable Patterns for auto-ledfx

1. **Modular DSP**: Delegate signal processing to a separate package
2. **Simple Config**: One threshold parameter for MVP
3. **Structured Output**: JSON for scene trigger events
4. **Pipeline Processing**: Clear stages from input to output

## Limitations

- File-based only (not real-time streaming)
- No FFT/frequency analysis (uses wavelets instead)
- Single-channel processing

## Adaptations Needed

For real-time use, need to:
- Replace file input with streaming audio buffer
- Process in overlapping frames
- Emit events via channels instead of JSON file
