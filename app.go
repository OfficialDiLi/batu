// Command Batu transcribes speech on device with the Cactus Whistle model.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	speechSampleRate = 16000
	maxRecordSeconds = 10 * 60
)

// captureStream is a microphone capture in progress.
type captureStream interface {
	Stop()
	Ended() <-chan struct{}
}

// appDeps lets tests replace the microphone and the speech model.
type appDeps struct {
	capture    func(rate int, samples func([]int16)) (captureStream, error)
	transcribe func() transcriber
}

func defaultDeps() appDeps {
	return appDeps{
		capture: func(rate int, samples func([]int16)) (captureStream, error) {
			return platformCapture(rate, samples)
		},
		transcribe: func() transcriber { return &whistleTranscriber{} },
	}
}

// Root is the app's only screen.
func Root(cx *core.Scope) core.Node { return newRoot(cx, defaultDeps()) }

func newRoot(cx *core.Scope, deps appDeps) core.Node {
	cx.SetTheme(batuTheme())
	cx.SetAppearance(core.AppearanceDark)
	c := newController(cx, deps)
	cx.Cleanup(c.close)
	return buildView(cx, c.state())
}

func micError(err error) string {
	return "Microphone: " + err.Error()
}

func main() { nsgo.Run(Root, nsgo.WindowSize(1040, 720)) }
