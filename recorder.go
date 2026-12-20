package main

import "sync"

// recorder collects 16-bit mono samples from the audio callback, keeping at
// most maxRecordSeconds of audio.
type recorder struct {
	mu      sync.Mutex
	samples []int16
	full    bool
}

func (r *recorder) add(samples []int16) {
	r.mu.Lock()
	defer r.mu.Unlock()
	room := maxRecordSeconds*speechSampleRate - len(r.samples)
	if room <= 0 {
		r.full = true
		return
	}
	if len(samples) > room {
		samples = samples[:room]
		r.full = true
	}
	r.samples = append(r.samples, samples...)
}

func (r *recorder) take() ([]int16, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	samples, full := r.samples, r.full
	r.samples, r.full = nil, false
	return samples, full
}
