package gallery

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/mira-lake/mila-ui/ui/recorder"
)

type microphoneCallbacks struct {
	ready  func()
	level  func(float32)
	failed func(string)
}

type microphoneOpener func(microphoneCallbacks) func()

type recorderInput struct {
	open    microphoneOpener
	publish func(func())
	cancel  func()
	epoch   uint64
	pending bool
}

func (s *State) bindRecorderInput(d *recorderDemo) {
	if d.input == nil && s.Recorders.open != nil {
		d.input = &recorderInput{open: s.Recorders.open, publish: s.publish}
		d.Microphone = true
	}
}

func (d *recorderDemo) startMicrophone() {
	d.stopMicrophone()
	in := d.input
	in.epoch++
	epoch := in.epoch
	in.pending, d.Last = true, "MicRequest"
	d.Samples = [56]float32{}
	d.Elapsed = 0
	post := func(fn func()) {
		in.publish(func() {
			if in.epoch == epoch {
				fn()
			}
		})
	}
	cancel := in.open(microphoneCallbacks{
		ready: func() {
			post(func() {
				in.pending = false
				d.Phase, d.Started, d.Last = recorder.Recording, time.Time{}, "MicListening"
			})
		},
		level: func(level float32) {
			post(func() {
				if d.Phase != recorder.Recording {
					return
				}
				copy(d.Samples[:], d.Samples[1:])
				d.Samples[len(d.Samples)-1] = level
			})
		},
		failed: func(key string) {
			post(func() { d.stopMicrophone(); d.Last = key })
		},
	})
	if in.epoch == epoch {
		in.cancel = cancel
	} else if cancel != nil {
		cancel()
	}
}

func (d *recorderDemo) stopMicrophone() {
	if in := d.input; in != nil {
		in.epoch++
		if in.pending || in.cancel != nil {
			d.Phase, d.Last = recorder.Idle, "MicStopped"
		}
		in.pending = false
		cancel := in.cancel
		in.cancel = nil
		if cancel != nil {
			cancel()
		}
	}
}

func (f *recorderFamily) stopMicrophones() {
	for _, group := range []*[2]recorderDemo{&f.Forms, &f.Modules, &f.Previews} {
		for i := range group {
			group[i].stopMicrophone()
		}
	}
}

// microphoneLevel turns one local float32 PCM window into a visual amplitude.
// The capture adapter discards the window after use; there is no audio encoder.
func microphoneLevel(pcm []byte) float32 {
	n := len(pcm) / 4
	if n == 0 {
		return 0
	}
	var sum float64
	for i := 0; i < n; i++ {
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[i*4:])))
		sum += v * v
	}
	if sum == 0 {
		return 0
	}
	db := 20 * math.Log10(math.Sqrt(sum/float64(n)))
	return float32(min(1, max(0, (db+60)/54)))
}
