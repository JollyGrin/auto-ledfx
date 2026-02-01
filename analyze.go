package main

import (
	"math"
	"math/cmplx"
	"time"

	"github.com/madelynnblue/go-dsp/fft"
	"github.com/madelynnblue/go-dsp/window"
)

type OnsetEvent struct {
	Time     time.Time
	Strength float64
}

type AdaptiveThreshold struct {
	average float64
	alpha   float64 // smoothing factor
	mult    float64 // threshold multiplier
}

func NewAdaptiveThreshold(alpha, mult float64) *AdaptiveThreshold {
	return &AdaptiveThreshold{
		average: 0,
		alpha:   alpha,
		mult:    mult,
	}
}

func (t *AdaptiveThreshold) Exceeds(value float64) bool {
	isAbove := value > t.average*t.mult
	t.average = t.alpha*value + (1-t.alpha)*t.average
	return isAbove
}

type Analyzer struct {
	prevSpectrum []float64
	threshold    *AdaptiveThreshold
	sensitivity  float64
}

func NewAnalyzer(sensitivity float64) *Analyzer {
	// Map sensitivity (0-1) to threshold multiplier (2.0-1.0)
	// Higher sensitivity = lower multiplier = more detections
	mult := 2.0 - sensitivity
	if mult < 1.0 {
		mult = 1.0
	}

	return &Analyzer{
		prevSpectrum: nil,
		threshold:    NewAdaptiveThreshold(0.1, mult),
		sensitivity:  sensitivity,
	}
}

func (a *Analyzer) Process(frame []float32) *OnsetEvent {
	// Convert to float64 for DSP operations
	samples := make([]float64, len(frame))
	for i, s := range frame {
		samples[i] = float64(s)
	}

	// 1. Apply Hann window
	window.Apply(samples, window.Hann)

	// 2. Compute FFT
	spectrum := fft.FFTReal(samples)

	// 3. Get magnitudes (only need first half due to symmetry)
	magnitudes := make([]float64, len(spectrum)/2)
	for i := range magnitudes {
		magnitudes[i] = cmplx.Abs(spectrum[i])
	}

	// 4. Compute spectral flux (half-wave rectified)
	flux := 0.0
	if a.prevSpectrum != nil && len(a.prevSpectrum) == len(magnitudes) {
		for i, mag := range magnitudes {
			diff := mag - a.prevSpectrum[i]
			if diff > 0 {
				flux += diff
			}
		}
	}
	a.prevSpectrum = magnitudes

	// 5. Normalize flux by number of bins
	if len(magnitudes) > 0 {
		flux /= float64(len(magnitudes))
	}

	// 6. Check against adaptive threshold
	if a.threshold.Exceeds(flux) && flux > 0.001 { // minimum flux to avoid silence triggers
		return &OnsetEvent{
			Time:     time.Now(),
			Strength: flux,
		}
	}
	return nil
}

// RMS calculates root mean square of samples (useful for energy measurement)
func RMS(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		sum += float64(s) * float64(s)
	}
	return math.Sqrt(sum / float64(len(samples)))
}

// EnergyState represents the current energy level of the audio
type EnergyState int

const (
	EnergyLow EnergyState = iota
	EnergyMedium
	EnergyHigh
)

func (s EnergyState) String() string {
	switch s {
	case EnergyLow:
		return "LOW"
	case EnergyMedium:
		return "MEDIUM"
	case EnergyHigh:
		return "HIGH"
	default:
		return "UNKNOWN"
	}
}

// EnergyEvent is emitted when the energy state changes
type EnergyEvent struct {
	Time     time.Time
	State    EnergyState
	Level    float64
	PrevState EnergyState
}

// EnergyConfig configures the energy tracker
type EnergyConfig struct {
	WindowDuration time.Duration
	LowThreshold   float64
	HighThreshold  float64
	FrameRate      float64 // frames per second (~43 at 1024 samples @ 44.1kHz)
}

// DefaultEnergyConfig returns sensible defaults
func DefaultEnergyConfig() EnergyConfig {
	return EnergyConfig{
		WindowDuration: 5 * time.Second,
		LowThreshold:   0.3,
		HighThreshold:  0.7,
		FrameRate:      43.0, // 44100 / 1024
	}
}

// EnergyTracker tracks audio energy levels over time
type EnergyTracker struct {
	config      EnergyConfig
	state       EnergyState
	envelope    float64   // asymmetric envelope follower
	buffer      []float64 // circular buffer for rolling average
	bufferIndex int
	bufferFull  bool
	calibMin    float64 // continuous calibration minimum
	calibMax    float64 // continuous calibration maximum
}

// NewEnergyTracker creates a new energy tracker
func NewEnergyTracker(cfg EnergyConfig) *EnergyTracker {
	// Calculate buffer size based on window duration and frame rate
	bufferSize := int(cfg.WindowDuration.Seconds() * cfg.FrameRate)
	if bufferSize < 1 {
		bufferSize = 1
	}

	return &EnergyTracker{
		config:      cfg,
		state:       EnergyLow,
		envelope:    0,
		buffer:      make([]float64, bufferSize),
		bufferIndex: 0,
		bufferFull:  false,
		calibMin:    0.0001, // small initial value to avoid division by zero
		calibMax:    0.001,  // small initial max, will grow with audio
	}
}

// Process processes a frame and returns an EnergyEvent if state changed
func (e *EnergyTracker) Process(frame []float32) *EnergyEvent {
	// 1. Calculate frame RMS
	rms := RMS(frame)

	// 2. Update envelope (asymmetric: fast attack, slow release)
	const attack = 0.125   // 1/8
	const release = 0.002  // ~1/512
	if rms > e.envelope {
		e.envelope += (rms - e.envelope) * attack
	} else {
		e.envelope += (rms - e.envelope) * release
	}

	// 3. Update calibration min/max (slow adaptation)
	const calibAlpha = 0.001
	if e.envelope < e.calibMin {
		e.calibMin = e.envelope
	} else {
		// Slowly drift min up towards current envelope
		e.calibMin += (e.envelope - e.calibMin) * calibAlpha * 0.1
	}
	if e.envelope > e.calibMax {
		e.calibMax = e.envelope
	} else {
		// Slowly drift max down towards current envelope
		e.calibMax += (e.envelope - e.calibMax) * calibAlpha
	}

	// Ensure min < max
	if e.calibMax <= e.calibMin {
		e.calibMax = e.calibMin + 0.0001
	}

	// 4. Normalize energy to 0-1 using calibrated range
	normalized := (e.envelope - e.calibMin) / (e.calibMax - e.calibMin)
	if normalized < 0 {
		normalized = 0
	}
	if normalized > 1 {
		normalized = 1
	}

	// 5. Add to circular buffer
	e.buffer[e.bufferIndex] = normalized
	e.bufferIndex = (e.bufferIndex + 1) % len(e.buffer)
	if e.bufferIndex == 0 {
		e.bufferFull = true
	}

	// 6. Calculate rolling average
	var sum float64
	count := len(e.buffer)
	if !e.bufferFull {
		count = e.bufferIndex
		if count == 0 {
			count = 1
		}
	}
	for i := 0; i < count; i++ {
		sum += e.buffer[i]
	}
	avgEnergy := sum / float64(count)

	// 7. State machine with hysteresis
	prevState := e.state
	const hysteresis = 0.1 // 10% hysteresis

	switch e.state {
	case EnergyLow:
		if avgEnergy > e.config.LowThreshold {
			e.state = EnergyMedium
		}
	case EnergyMedium:
		if avgEnergy > e.config.HighThreshold {
			e.state = EnergyHigh
		} else if avgEnergy < e.config.LowThreshold*(1-hysteresis) {
			e.state = EnergyLow
		}
	case EnergyHigh:
		if avgEnergy < e.config.HighThreshold*(1-hysteresis) {
			e.state = EnergyMedium
		}
	}

	// 8. Return event if state changed
	if e.state != prevState {
		return &EnergyEvent{
			Time:      time.Now(),
			State:     e.state,
			Level:     avgEnergy,
			PrevState: prevState,
		}
	}
	return nil
}

// CurrentState returns the current energy state
func (e *EnergyTracker) CurrentState() EnergyState {
	return e.state
}

// CurrentLevel returns the current normalized energy level (0-1)
func (e *EnergyTracker) CurrentLevel() float64 {
	// Calculate current rolling average
	var sum float64
	count := len(e.buffer)
	if !e.bufferFull {
		count = e.bufferIndex
		if count == 0 {
			return 0
		}
	}
	for i := 0; i < count; i++ {
		sum += e.buffer[i]
	}
	return sum / float64(count)
}

// CalibrationRange returns the current min/max calibration values
func (e *EnergyTracker) CalibrationRange() (min, max float64) {
	return e.calibMin, e.calibMax
}
