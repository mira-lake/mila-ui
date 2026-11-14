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
	tt := ui.NewTester(s.View, 1280, 900)
	d := &s.Recorders.Forms[1]
	flush := func() {
		for len(queue) > 0 {
			fn := queue[0]
			queue = queue[1:]
			fn()
		}
		tt.Frame()
	}
	if !d.Microphone {
		t.Fatal("web-capable detail must offer real input by default")
	}
	mustClick(t, tt, "开始录音")
	if opened != 1 || !d.input.pending || d.Phase != recorder.Idle {
		t.Fatal("permission request must precede the recording phase")
	}
	callbacks.ready()
	flush()
	if d.Phase != recorder.Recording || d.input.pending {
		t.Fatal("ready input did not open the recorder")
	}
	callbacks.level(.72)
	flush()
	if d.Samples[55] != .72 {
		t.Fatal("real amplitude was overwritten by the simulated signal")
	}
	callbacks.level(.91) // Already queued when Finish releases capture.
	mustClick(t, tt, "完成录音")
	flush()
	if stopped != 1 || d.Phase != recorder.Idle || d.Samples[55] != .72 {
		t.Fatal("finish must release input immediately and reject queued levels")
	}
	tt.Advance(time.Second)
	mustClick(t, tt, "开始录音")
	mustClick(t, tt, "取消等待")
	callbacks.ready() // Browser permission granted after cancellation.
	flush()
	if d.Phase != recorder.Idle || stopped != 2 {
		t.Fatal("late permission completion reopened cancelled capture")
	}
	mustClick(t, tt, "开始录音")
	callbacks.failed("MicDenied")
	flush()
	if d.Last != "MicDenied" || d.input.pending || stopped != 3 {
		t.Fatal("permission failure did not settle and release its request")
	}
	mustClick(t, tt, "开始录音")
	callbacks.ready()
	flush()
	s.RestoreBrowserLocation("#components/Button-01")
	flush()
	if stopped != 4 || d.Phase != recorder.Idle {
		t.Fatal("leaving the example retained microphone capture")
	}
	s.RestoreBrowserLocation("#components/Recorder-02")
	flush()
	mustClick(t, tt, "开始录音")
	s.Close()
	callbacks.ready()
	flush()
	if stopped != 5 || d.Phase != recorder.Idle {
		t.Fatal("closed window accepted late microphone readiness")
	}
}
