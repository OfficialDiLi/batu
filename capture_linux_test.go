package main

import (
	"os/exec"
	"testing"
	"time"
)

func TestPlatformCapture(t *testing.T) {
	if _, err := exec.LookPath("arecord"); err != nil {
		t.Skip("arecord not installed")
	}
	got := make(chan int, 8)
	s, err := platformCapture(speechSampleRate, func(samples []int16) {
		select {
		case got <- len(samples):
		default:
		}
	})
	if err != nil {
		t.Fatalf("platformCapture: %v", err)
	}
	defer func() {
		s.Stop()
		<-s.Ended()
	}()
	select {
	case n := <-got:
		if n == 0 {
			t.Fatal("captured no samples")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no samples within 3s")
	}
}
