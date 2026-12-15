package gallery

import (
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

func TestMicrophonePCMLevels(t *testing.T) {
	previous := float32(-1)
	for _, amplitude := range []float32{0, .0001, .002, .02, .2, 1} {
		pcm := make([]byte, 2048*4)
		for i := 0; i < 2048; i++ {
			v := amplitude * float32(math.Sin(2*math.Pi*float64(i)/32))
			binary.LittleEndian.PutUint32(pcm[i*4:], math.Float32bits(v))
		}
		level := microphoneLevel(pcm)
		if level < previous || level < 0 || level > 1 || amplitude == 0 && level != 0 || amplitude == 1 && level != 1 {
			t.Fatalf("invalid microphone level: amplitude=%v level=%v previous=%v", amplitude, level, previous)
		}
		previous = level
	}
	if microphoneLevel(nil) != 0 {
		t.Fatal("empty PCM must be silent")
	}
}

func TestRecorderLiveMicrophoneLifecycle(t *testing.T) {
	s := New()
	var callbacks microphoneCallbacks
	var queue []func()
	opened, stopped := 0, 0
	s.ConfigureHost(func(fn func()) { queue = append(queue, fn) })
	s.Recorders.open = func(cb microphoneCallbacks) func() {
		opened++
		callbacks = cb
		return func() { stopped++ }
	}
	s.RestoreBrowserLocation("#components/Recorder-02")
	tt := newGalleryTester(t, s.View, 1280, 900)
	d := &s.Recorders.Forms[1]
	flush := func() {
		for len(queue) > 0 {
			fn := queue[0]
			queue = queue[1:]
			fn()
		}
		tt.Frame()
	}
	if !d.Microphone.Peek() {
		t.Fatal("web-capable detail must offer real input by default")
	}
	mustClick(t, tt, "开始录音")
	if opened != 1 || !d.input.pending.Peek() || d.phase() != recorder.Idle {
		t.Fatal("permission request must precede the recording phase")
	}
	callbacks.ready()
	flush()
	if d.phase() != recorder.Recording || d.input.pending.Peek() {
		t.Fatal("ready input did not open the recorder")
	}
	callbacks.level(.72)
	flush()
	if (*d.Samples.Peek())[55] != .72 {
		t.Fatal("real amplitude was overwritten by the simulated signal")
	}
	callbacks.level(.91) // Already queued when Finish releases capture.
	mustClick(t, tt, "完成录音")
	flush()
	if stopped != 1 || d.phase() != recorder.Idle || (*d.Samples.Peek())[55] != .72 {
		t.Fatal("finish must release input immediately and reject queued levels")
	}
	tt.Advance(time.Second)
	mustClick(t, tt, "开始录音")
	mustClick(t, tt, "取消等待")
	callbacks.ready() // Browser permission granted after cancellation.
	flush()
	if d.phase() != recorder.Idle || stopped != 2 {
		t.Fatal("late permission completion reopened cancelled capture")
	}
	mustClick(t, tt, "开始录音")
	callbacks.failed("MicDenied")
	flush()
	if d.Last.Peek() != "MicDenied" || d.input.pending.Peek() || stopped != 3 {
		t.Fatal("permission failure did not settle and release its request")
	}
	mustClick(t, tt, "开始录音")
	callbacks.ready()
	flush()
	s.RestoreBrowserLocation("#components/Button-01")
	flush()
	if stopped != 4 || d.phase() != recorder.Idle {
		t.Fatal("leaving the example retained microphone capture")
	}
	s.RestoreBrowserLocation("#components/Recorder-02")
	flush()
	mustClick(t, tt, "开始录音")
	s.Close()
	callbacks.ready()
	flush()
	if stopped != 5 || d.phase() != recorder.Idle {
		t.Fatal("closed window accepted late microphone readiness")
	}
}

func TestRecorderSynchronousInputAndLateReady(t *testing.T) {
	var d recorderDemo
	d.seed()
	d.Microphone.Set(true)
	stopped := 0
	var old microphoneCallbacks
	d.input = &recorderInput{
		publish: func(fn func()) { fn() },
		pending: ui.NewSignal(false),
		open: func(cb microphoneCallbacks) func() {
			old = cb
			cb.failed("MicDenied")
			return func() { stopped++ }
		},
	}
	tt := newGalleryTester(t, func() { renderRecorder(&d) }, 500, 160)
	tt.SetLocale("en")
	mustClick(t, tt, "Start recording")
	if d.Last.Peek() != "MicDenied" || stopped != 1 || d.pending() {
		t.Fatal("synchronous failure left a live capture")
	}
	d.input.open = func(cb microphoneCallbacks) func() {
		cb.ready()
		cb.level(.5)
		return func() { stopped++ }
	}
	mustClick(t, tt, "Start recording")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	old.ready()
	old.level(.9)
	tt.Advance(time.Second)
	if d.phase() != recorder.Recording || (*d.Samples.Peek())[55] != .5 || !tt.HasText("0:01") {
		t.Fatal("new microphone lost its clock or level")
	}
	tt.SetWindowHidden(true)
	if stopped != 2 || d.phase() != recorder.Idle || tt.Timers() != 0 {
		t.Fatalf("hidden microphone stopped=%d phase=%v timers=%d", stopped, d.phase(), tt.Timers())
	}
}
