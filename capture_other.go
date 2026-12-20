//go:build !linux || android

package main

import "github.com/nsgo-dev/nsgo/microphone"

func platformCapture(rate int, samples func([]int16)) (captureStream, error) {
	return microphone.Capture(rate, samples)
}
