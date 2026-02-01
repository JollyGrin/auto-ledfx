package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/gen2brain/malgo"
)

type AudioConfig struct {
	SampleRate uint32
	FrameSize  uint32
	DeviceID   *string
}

func DefaultAudioConfig() AudioConfig {
	return AudioConfig{
		SampleRate: 44100,
		FrameSize:  1024,
		DeviceID:   nil,
	}
}

func StartCapture(ctx context.Context, cfg AudioConfig) (<-chan []float32, error) {
	malgoCtx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to init audio context: %w", err)
	}

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = malgo.FormatF32
	deviceConfig.Capture.Channels = 1
	deviceConfig.SampleRate = cfg.SampleRate
	deviceConfig.PeriodSizeInFrames = cfg.FrameSize
	deviceConfig.Periods = 2

	frames := make(chan []float32, 16)

	onData := func(_, inputSamples []byte, frameCount uint32) {
		if len(inputSamples) == 0 {
			return
		}
		samples := bytesToFloat32(inputSamples)
		select {
		case frames <- samples:
		default:
			// drop frame if channel full (avoid blocking audio callback)
		}
	}

	device, err := malgo.InitDevice(malgoCtx.Context, deviceConfig, malgo.DeviceCallbacks{
		Data: onData,
	})
	if err != nil {
		malgoCtx.Uninit()
		return nil, fmt.Errorf("failed to init audio device: %w", err)
	}

	if err := device.Start(); err != nil {
		device.Uninit()
		malgoCtx.Uninit()
		return nil, fmt.Errorf("failed to start audio device: %w", err)
	}

	// Cleanup goroutine
	go func() {
		<-ctx.Done()
		device.Stop()
		device.Uninit()
		malgoCtx.Uninit()
		close(frames)
	}()

	return frames, nil
}

func bytesToFloat32(data []byte) []float32 {
	samples := make([]float32, len(data)/4)
	for i := range samples {
		bits := binary.LittleEndian.Uint32(data[i*4:])
		samples[i] = math.Float32frombits(bits)
	}
	return samples
}

func ListAudioDevices() error {
	malgoCtx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return fmt.Errorf("failed to init audio context: %w", err)
	}
	defer malgoCtx.Uninit()

	devices, err := malgoCtx.Devices(malgo.Capture)
	if err != nil {
		return fmt.Errorf("failed to enumerate devices: %w", err)
	}

	fmt.Println("Capture devices:")
	for i, d := range devices {
		fmt.Printf("  %d: %s\n", i, d.Name())
	}
	return nil
}
