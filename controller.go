package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type historyEntry struct {
	Time     string
	Duration string
	Lang     string
	Text     string
}

type controller struct {
	cx         *core.Scope
	deps       appDeps
	model      transcriber
	rec        *recorder
	started    *core.Signal[bool]
	recording  *core.Signal[bool]
	busy       *core.Signal[bool]
	status     *core.Signal[string]
	transcript *core.Signal[string]
	elapsed    *core.Signal[int]
	phase      *core.Signal[int]
	levels     *core.Signal[[]float32]
	lang       *core.Signal[string]
	history    *core.Signal[[]historyEntry]
	toast      *core.Signal[string]
	toastSeq   int
	mu         sync.Mutex
	stream     captureStream
	cancel     chan struct{}
}

const (
	idleStatus   = "Ready to record"
	listenStatus = "Listening…"
)

func newController(cx *core.Scope, deps appDeps) *controller {
	return &controller{
		cx: cx, deps: deps, model: deps.transcribe(), rec: &recorder{},
		started:    core.NewSignal(cx, false),
		recording:  core.NewSignal(cx, false),
		busy:       core.NewSignal(cx, false),
		status:     core.NewSignal(cx, idleStatus),
		transcript: core.NewSignal(cx, ""),
		elapsed:    core.NewSignal(cx, 0),
		phase:      core.NewSignal(cx, 0),
		levels:     core.NewSignalFunc(cx, []float32(nil), nil),
		lang:       core.NewSignal(cx, "en"),
		history:    core.NewSignalFunc(cx, []historyEntry(nil), nil),
		toast:      core.NewSignal(cx, ""),
	}
}

// state is what the view reads and calls.
func (c *controller) state() viewState {
	return viewState{
		started: c.started, recording: c.recording, busy: c.busy, status: c.status, transcript: c.transcript,
		elapsed: c.elapsed, phase: c.phase, levels: c.levels, lang: c.lang, history: c.history, toast: c.toast,
		enter: func() { c.started.Set(true) }, leave: func() { c.started.Set(false) }, toggle: c.toggle, copyText: c.copyTranscript, clear: c.clear, loadWAV: c.loadWAV,
		toggleTheme: c.toggleTheme, selectHistory: c.selectHistory, setLang: c.lang.Set,
	}
}

func (c *controller) showToast(msg string) {
	c.toastSeq++
	seq := c.toastSeq
	c.toast.Set(msg)
	time.AfterFunc(2400*time.Millisecond, func() {
		c.cx.Post(func() {
			if c.toastSeq == seq {
				c.toast.Set("")
			}
		})
	})
}

func formatDuration(sec int) string { return fmt.Sprintf("%02d:%02d", sec/60, sec%60) }

func wordCount(s string) int { return len(strings.Fields(s)) }

func (c *controller) toggle() {
	if c.busy.Get() {
		return
	}
	if c.recording.Get() {
		c.stopRecording()
		return
	}
	c.startRecording()
}

func (c *controller) startRecording() {
	c.rec.take()
	c.levels.Set(nil)
	s, err := c.deps.capture(speechSampleRate, func(samples []int16) {
		c.rec.add(samples)
		c.pushLevel(samples)
	})
	if err != nil {
		c.status.Set(micError(err))
		return
	}
	cancel := make(chan struct{})
	c.mu.Lock()
	c.stream = s
	c.cancel = cancel
	c.mu.Unlock()
	c.recording.Set(true)
	c.elapsed.Set(0)
	c.status.Set(listenStatus)
	go func() {
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		n := 0
		for {
			select {
			case <-cancel:
				return
			case <-tick.C:
				n++
				c.cx.Post(func() {
					select {
					case <-cancel:
						return
					default:
					}
					c.phase.Update(func(v int) int { return v + 1 })
					if n%20 == 0 {
						c.elapsed.Update(func(v int) int { return v + 1 })
					}
				})
			}
		}
	}()
}

// pushLevel adds a chunk's loudness to the waveform's recent levels.
func (c *controller) pushLevel(samples []int16) {
	if len(samples) == 0 {
		return
	}
	var sum float64
	for _, s := range samples {
		v := float64(s) / 32768
		sum += v * v
	}
	level := float32(math.Sqrt(sum / float64(len(samples))))
	c.cx.Post(func() {
		c.levels.Update(func(levels []float32) []float32 {
			levels = append(levels, level)
			if len(levels) > 56 {
				levels = levels[len(levels)-56:]
			}
			return levels
		})
	})
}

func (c *controller) stopRecording() {
	c.mu.Lock()
	s := c.stream
	cancel := c.cancel
	c.stream = nil
	c.cancel = nil
	c.mu.Unlock()
	if cancel != nil {
		close(cancel)
	}
	if s == nil {
		return
	}
	s.Stop()
	<-s.Ended()
	c.phase.Set(0)
	samples, full := c.rec.take()
	c.recording.Set(false)
	if len(samples) == 0 {
		c.status.Set("Nothing was recorded.")
		return
	}
	c.transcribeAsync(pcmFloat32(samples), len(samples)/speechSampleRate, full)
}

func (c *controller) transcribeAsync(pcm []float32, duration int, full bool) {
	c.busy.Set(true)
	c.status.Set("Transcribing…")
	if full {
		c.status.Set(fmt.Sprintf("Transcribing the first %d minutes…", maxRecordSeconds/60))
	}
	lang := c.lang.Get()
	go func() {
		text, err := c.model.Transcribe(context.Background(), pcm, lang)
		c.cx.Post(func() {
			c.busy.Set(false)
			if err != nil {
				c.status.Set(err.Error())
				return
			}
			text = strings.TrimSpace(text)
			if text == "" {
				c.status.Set("No speech recognized.")
				return
			}
			c.transcript.Set(text)
			c.addHistory(text, formatDuration(duration), lang)
			c.status.Set(idleStatus)
			c.showToast("Saved to history")
		})
	}()
}

func (c *controller) addHistory(text, duration, lang string) {
	entry := historyEntry{Time: time.Now().Format("3:04 PM"), Duration: duration, Lang: lang, Text: text}
	c.history.Update(func(h []historyEntry) []historyEntry {
		next := append([]historyEntry{entry}, h...)
		if len(next) > 20 {
			next = next[:20]
		}
		return next
	})
}

func (c *controller) copyTranscript() {
	text := strings.TrimSpace(c.transcript.Get())
	if text == "" {
		c.showToast("Nothing to copy yet")
		return
	}
	c.cx.SetClipboard(text)
	c.showToast("Copied to clipboard")
}

func (c *controller) clear() {
	c.transcript.Set("")
	c.elapsed.Set(0)
	c.status.Set(idleStatus)
}

func (c *controller) toggleTheme() {
	if c.cx.Dark() {
		c.cx.SetAppearance(core.AppearanceLight)
		return
	}
	c.cx.SetAppearance(core.AppearanceDark)
}

func (c *controller) selectHistory(e historyEntry) {
	c.transcript.Set(e.Text)
	c.showToast("Loaded from history")
}

func (c *controller) loadWAV() {
	c.cx.PickFiles(core.PickFilesOptions{Types: []string{".wav"}, Title: "Choose a WAV file", Button: "Transcribe"}, func(files []core.File, err error) {
		if err != nil {
			c.showToast("Could not open the file")
			return
		}
		if len(files) > 0 {
			c.started.Set(true)
			c.loadWAVFile(files[0])
		}
	})
}

func readCoreFile(f core.File) ([]byte, error) {
	if f.Path != "" {
		return os.ReadFile(f.Path)
	}
	if f.Opener != nil {
		r, err := f.Opener()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return io.ReadAll(io.LimitReader(r, 256<<20))
	}
	return nil, fmt.Errorf("the file cannot be read on this platform")
}

func (c *controller) loadWAVFile(f core.File) {
	if c.recording.Get() {
		c.stopRecording()
	}
	c.status.Set("Transcribing " + f.Name + "…")
	go func() {
		data, err := readCoreFile(f)
		if err == nil {
			var pcm []float32
			pcm, err = decodeWAV(data)
			if err == nil {
				c.cx.Post(func() { c.transcribeAsync(pcm, len(pcm)/speechSampleRate, false) })
				return
			}
		}
		msg := "Could not read " + f.Name + ": " + err.Error()
		c.cx.Post(func() { c.status.Set(msg) })
	}()
}

func (c *controller) close() {
	c.mu.Lock()
	s := c.stream
	cancel := c.cancel
	c.stream = nil
	c.cancel = nil
	c.mu.Unlock()
	if cancel != nil {
		close(cancel)
	}
	if s != nil {
		s.Stop()
		<-s.Ended()
	}
	_ = c.model.Close()
}
