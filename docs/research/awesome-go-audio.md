# awesome-go Audio Libraries

**Repo**: https://github.com/avelino/awesome-go
**Relevance**: HIGH - Curated Go ecosystem for audio I/O

## Audio Libraries Overview

| Library | Purpose | Use Case for auto-ledfx |
|---------|---------|------------------------|
| **PortAudio** | Cross-platform audio I/O | Primary audio capture |
| **malgo** | miniaudio bindings, lightweight | Alternative to PortAudio |
| **GoAudio** | Audio processing | DSP utilities |
| **beep** | Playback and manipulation | Testing with audio files |
| **Oto** | Low-level playback | Output only, not needed |
| **flac/minimp3/gaad** | Format decoders | File loading for tests |

## gordonklaus/portaudio

**Repo**: https://github.com/gordonklaus/portaudio

### Key Types

```go
type Stream           // Audio hardware access
type StreamParameters // Input/output config, sample rate, buffer size
type DeviceInfo       // Device metadata (channels, latencies, sample rates)
```

### Two Operation Modes

1. **Callback-based**: Function called for each audio buffer
2. **Blocking I/O**: Read/Write methods on Stream

### Device Enumeration

```go
devices, _ := portaudio.Devices()
defaultInput, _ := portaudio.DefaultInputDevice()

// Or via host APIs
hostApi, _ := portaudio.DefaultHostApi()
for _, device := range hostApi.Devices {
    // ...
}
```

### Stream Opening

```go
// Blocking mode with buffer
stream, _ := portaudio.OpenDefaultStream(1, 0, 44100, 1024, buffer)

// Callback mode
stream, _ := portaudio.OpenDefaultStream(1, 0, 44100, 1024, callback)
```

### Go-Specific Patterns

- **Reflection-based buffer handling**: Automatically determines sample format
- **Pointer safety**: Maintains id-keyed map to satisfy cgo constraints
- **Custom error types**: Wraps platform errors with context

## gen2brain/malgo

**Repo**: https://github.com/gen2brain/malgo

### Simpler API (miniaudio wrapper)

```go
ctx, _ := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
defer ctx.Uninit()

deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
deviceConfig.Capture.Format = malgo.FormatS16
deviceConfig.Capture.Channels = 1
deviceConfig.SampleRate = 44100
```

### Callback Pattern

```go
onRecvFrames := func(pOutput, pInput []byte, frameCount uint32) {
    // pInput contains captured audio
    // Process or append to buffer
}

callbacks := malgo.DeviceCallbacks{
    Data: onRecvFrames,
}

device, _ := malgo.InitDevice(ctx.Context, deviceConfig, callbacks)
device.Start()
```

**Lesson**: malgo has simpler callback signature than PortAudio.

### Platform Support

- Windows: WASAPI, DirectSound, WinMM
- macOS/iOS: CoreAudio
- Linux: PulseAudio, ALSA, JACK
- No external deps on Windows/macOS

## mjibson/go-dsp

**Repo**: https://github.com/mjibson/go-dsp

### FFT

```go
import "github.com/mjibson/go-dsp/fft"

// Real FFT
result := fft.FFTReal(samples)  // Returns []complex128
```

### Spectral Analysis

```go
import "github.com/mjibson/go-dsp/spectral"

// Power spectral density
psd := spectral.Pwelch(samples, sampleRate, windowSize)
```

### Window Functions

```go
import "github.com/mjibson/go-dsp/window"

windowed := window.Hann(samples)
windowed := window.Hamming(samples)
windowed := window.Bartlett(samples)
```

## Recommended Stack for auto-ledfx

```
Audio Capture:  malgo (simpler) or portaudio (more control)
FFT:            go-dsp/fft
Windowing:      go-dsp/window
Testing:        beep (for loading audio files)
```

## Integration Pattern

```go
// Capture → Process → Emit events
func captureLoop(device *malgo.Device, events chan<- BeatEvent) {
    onRecvFrames := func(_, input []byte, frameCount uint32) {
        samples := bytesToFloat32(input)

        // Apply window
        windowed := window.Hann(samples)

        // FFT
        spectrum := fft.FFTReal(windowed)

        // Detect beat...
        if beat {
            events <- BeatEvent{Time: time.Now()}
        }
    }
    // ...
}
```
