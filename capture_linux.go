//go:build linux && !android

package main

import (
	"encoding/binary"
	"errors"
	"io"
	"os/exec"
	"strconv"
	"sync"
)

// platformCapture records 16-bit mono PCM with arecord. NSGo v0.7.0's Linux
// microphone.Capture uses PulseAudio's threaded mainloop, whose mutex can be
// unlocked from another OS thread and abort the process.
func platformCapture(rate int, samples func([]int16)) (captureStream, error) {
	path, err := exec.LookPath("arecord")
	if err != nil {
		return nil, errors.New("arecord is required (install alsa-utils)")
	}
	cmd := exec.Command(path, "-q", "-D", "default", "-f", "S16_LE", "-c", "1", "-r", strconv.Itoa(rate), "-t", "raw")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &commandStream{cmd: cmd, ended: make(chan struct{})}
	go s.read(stdout, samples)
	return s, nil
}

type commandStream struct {
	cmd   *exec.Cmd
	once  sync.Once
	ended chan struct{}
}

func (s *commandStream) Stop()                  { s.once.Do(func() { _ = s.cmd.Process.Kill() }) }
func (s *commandStream) Ended() <-chan struct{} { return s.ended }

func (s *commandStream) read(r io.Reader, samples func([]int16)) {
	defer close(s.ended)
	buf := make([]byte, 4096)
	var pending []byte
	for {
		n, err := r.Read(buf)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			usable := len(pending) / 2 * 2
			if usable > 0 {
				out := make([]int16, usable/2)
				for i := range out {
					out[i] = int16(binary.LittleEndian.Uint16(pending[i*2:]))
				}
				pending = append(pending[:0], pending[usable:]...)
				samples(out)
			}
		}
		if err != nil {
			break
		}
	}
	_ = s.cmd.Wait()
}
