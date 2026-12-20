package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

type fakeStream struct {
	ended chan struct{}
	once  sync.Once
}

func (f *fakeStream) Stop()                  { f.once.Do(func() { close(f.ended) }) }
func (f *fakeStream) Ended() <-chan struct{} { return f.ended }

type fakeTranscriber struct {
	got  []float32
	text string
	mu   sync.Mutex
}

func (f *fakeTranscriber) Transcribe(_ context.Context, pcm []float32, _ string) (string, error) {
	f.mu.Lock()
	f.got = append([]float32(nil), pcm...)
	f.mu.Unlock()
	return f.text, nil
}

func (f *fakeTranscriber) Close() error { return nil }

func TestRecordTranscribes(t *testing.T) {
	stream := &fakeStream{ended: make(chan struct{})}
	var emit func([]int16)
	model := &fakeTranscriber{text: "hello world"}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return newRoot(cx, appDeps{
			capture: func(_ int, samples func([]int16)) (captureStream, error) {
				emit = samples
				return stream, nil
			},
			transcribe: func() transcriber { return model },
		})
	})
	app.Press("id:get-started")
	app.Press("id:record")
	if emit == nil {
		t.Fatal("record did not start the microphone")
	}
	emit([]int16{16384, -16384})
	if got := app.Find("id:status").Text; got != "Listening…" {
		t.Fatalf("status = %q", got)
	}
	app.Press("id:record")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:transcript").Text == "hello world" })
	model.mu.Lock()
	defer model.mu.Unlock()
	if len(model.got) != 2 || model.got[0] != 0.5 || model.got[1] != -0.5 {
		t.Fatalf("PCM = %v, want [0.5 -0.5]", model.got)
	}
	if got := app.Find("id:status").Text; got != "Ready to record" {
		t.Fatalf("status after transcription = %q", got)
	}
	app.Press("id:back-welcome")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:get-started") != nil })
}
