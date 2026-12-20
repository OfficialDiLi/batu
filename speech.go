package main

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/zbiljic/cactus-go"
)

// transcriber turns 16 kHz mono PCM in [-1, 1] into text.
type transcriber interface {
	Transcribe(ctx context.Context, pcm []float32, language string) (string, error)
	Close() error
}

// whistleTranscriber lazily loads the Cactus Whistle speech model, so the app
// starts without downloading or loading it until the user first records.
type whistleTranscriber struct {
	mu      sync.Mutex
	whistle *cactus.Whistle
	closed  bool
}

func (t *whistleTranscriber) Transcribe(ctx context.Context, pcm []float32, language string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return "", errors.New("speech recognition is closed")
	}
	if t.whistle == nil {
		whistle, err := cactus.NewWhistle(ctx, cactus.WhistleConfig{})
		if err != nil {
			return "", fmt.Errorf("load speech model: %w", err)
		}
		t.whistle = whistle
	}
	if len(pcm) == 0 {
		return "", nil
	}
	transcript, err := t.whistle.Transcribe(ctx, pcm, cactus.AudioOptions{Language: language, WordTimestamps: true})
	if err != nil {
		return "", fmt.Errorf("transcribe: %w", err)
	}
	return transcript.Text, nil
}

func (t *whistleTranscriber) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	if t.whistle != nil {
		err := t.whistle.Close()
		t.whistle = nil
		return err
	}
	return nil
}

// pcmFloat32 converts 16-bit mono PCM samples to float32 normalized to [-1, 1].
func pcmFloat32(samples []int16) []float32 {
	pcm := make([]float32, len(samples))
	for i, s := range samples {
		// -32768 and 32767 map just inside [-1, 1]; Whisper rejects samples
		// outside that range.
		pcm[i] = float32(s) / 32768
	}
	return pcm
}
