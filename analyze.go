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
