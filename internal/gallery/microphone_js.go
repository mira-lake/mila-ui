//go:build js && wasm

package gallery

import "syscall/js"

// The application owns browser capture. Only normalized levels reach Recorder;
// its native UI and public contract have no dependency on Web Audio.
func availableMicrophone() microphoneOpener {
	requestPending := false
	return func(cb microphoneCallbacks) func() {
		if requestPending {
			cb.failed("MicPending")
			return func() {}
		}
		m := &browserMicrophone{callbacks: cb}
		m.guard(func() {
			g := js.Global()
			media := g.Get("navigator").Get("mediaDevices")
			constructor := g.Get("AudioContext")
			if !constructor.Truthy() {
				constructor = g.Get("webkitAudioContext")
			}
			if !media.Truthy() || media.Get("getUserMedia").Type() != js.TypeFunction || !constructor.Truthy() {
				m.fail("MicUnsupported")
				return
			}
			m.context = constructor.New()
			m.onPage = js.FuncOf(func(js.Value, []js.Value) any { m.fail("MicStopped"); return nil })
			m.onVisibility = js.FuncOf(func(js.Value, []js.Value) any {
				if g.Get("document").Get("hidden").Bool() {
					m.fail("MicStopped")
				}
				return nil
			})
			g.Call("addEventListener", "pagehide", m.onPage)
			g.Get("document").Call("addEventListener", "visibilitychange", m.onVisibility)
			// Resume within the click that requested capture, before awaiting the
			// permission prompt. Capture starts only when both promises succeed.
			microphoneThen(m.context.Call("resume"), func(js.Value) {
				m.running = true
				m.guard(m.activate)
			}, m.reject)
			permission := media.Call("getUserMedia", map[string]any{"audio": true, "video": false})
			settled := false
			microphoneThen(permission, func(stream js.Value) {
				settled = true
				requestPending = false
				if m.closed {
					stopMicrophoneTracks(stream)
					return
				}
				m.stream = stream
				m.guard(m.activate)
			}, func(err js.Value) {
				settled = true
				requestPending = false
				m.reject(err)
			})
			if !settled {
				requestPending = true
			}
		})
		return m.close
	}
}

type browserMicrophone struct {
	callbacks                microphoneCallbacks
	context, stream, source  js.Value
	analyser, samples, bytes js.Value
	timer                    js.Value
	tick, onEnded            js.Func
	onPage, onVisibility     js.Func
	closed, running          bool
	pcm                      [2048 * 4]byte
}

func (m *browserMicrophone) activate() {
	if m.closed || !m.running || !m.stream.Truthy() || m.timer.Type() == js.TypeNumber {
		return
	}
	tracks := m.stream.Call("getAudioTracks")
	if tracks.Length() == 0 || tracks.Index(0).Get("readyState").String() == "ended" {
		m.fail("MicStopped")
		return
	}
	m.source = m.context.Call("createMediaStreamSource", m.stream)
	m.analyser = m.context.Call("createAnalyser")
	m.analyser.Set("fftSize", 2048)
	m.samples = js.Global().Get("Float32Array").New(2048)
	m.bytes = js.Global().Get("Uint8Array").New(m.samples.Get("buffer"))
	// No connection to the speaker destination: the microphone is never echoed.
	m.source.Call("connect", m.analyser)
	m.tick = js.FuncOf(func(js.Value, []js.Value) any {
		m.guard(func() {
			if !m.closed {
				m.analyser.Call("getFloatTimeDomainData", m.samples)
				js.CopyBytesToGo(m.pcm[:], m.bytes)
				m.callbacks.level(microphoneLevel(m.pcm[:]))
			}
		})
		return nil
	})
	m.onEnded = js.FuncOf(func(js.Value, []js.Value) any { m.fail("MicStopped"); return nil })
	for i := 0; i < tracks.Length(); i++ {
		tracks.Index(i).Call("addEventListener", "ended", m.onEnded)
	}
	m.timer = js.Global().Call("setInterval", m.tick, int(recorderSamplePeriod.Milliseconds()))
	m.callbacks.ready()
}

func (m *browserMicrophone) reject(err js.Value) {
	key := "MicFailed"
	if err.Type() == js.TypeObject {
		if name := err.Get("name"); name.Type() == js.TypeString {
			switch name.String() {
			case "NotAllowedError", "SecurityError":
				key = "MicDenied"
			case "NotFoundError", "DevicesNotFoundError":
				key = "MicMissing"
			case "NotReadableError", "TrackStartError":
				key = "MicBusy"
			}
		}
	}
	m.fail(key)
}

func (m *browserMicrophone) guard(fn func()) {
	defer func() {
		if err := recover(); err != nil {
			if e, ok := err.(js.Error); ok {
				m.reject(e.Value)
			} else {
				panic(err)
			}
		}
	}()
	fn()
}

func (m *browserMicrophone) fail(key string) {
	if !m.closed {
		m.close()
		m.callbacks.failed(key)
	}
}

func (m *browserMicrophone) close() {
	if m.closed {
		return
	}
	m.closed = true
	g := js.Global()
	if m.timer.Type() == js.TypeNumber {
		g.Call("clearInterval", m.timer)
		m.timer = js.Undefined()
	}
	if m.tick.Value.Truthy() {
		m.tick.Release()
		m.tick = js.Func{}
	}
	if m.onPage.Value.Truthy() {
		g.Call("removeEventListener", "pagehide", m.onPage)
		g.Get("document").Call("removeEventListener", "visibilitychange", m.onVisibility)
		m.onPage.Release()
		m.onVisibility.Release()
	}
	if m.stream.Truthy() {
		tracks := m.stream.Call("getAudioTracks")
		for i := 0; i < tracks.Length(); i++ {
			if m.onEnded.Value.Truthy() {
				tracks.Index(i).Call("removeEventListener", "ended", m.onEnded)
			}
		}
		stopMicrophoneTracks(m.stream)
	}
	if m.onEnded.Value.Truthy() {
		m.onEnded.Release()
	}
	if m.source.Truthy() {
		m.source.Call("disconnect")
	}
	if m.context.Truthy() && m.context.Get("state").String() != "closed" {
		m.context.Call("close")
	}
	clear(m.pcm[:])
	if m.samples.Truthy() {
		m.samples.Call("fill", 0)
	}
}

func stopMicrophoneTracks(stream js.Value) {
	tracks := stream.Call("getTracks")
	for i := 0; i < tracks.Length(); i++ {
		tracks.Index(i).Call("stop")
	}
}

// Promise handlers stay alive until settlement, even after cancellation: a
// late permission grant must stop its new tracks instead of reopening capture.
func microphoneThen(promise js.Value, success, failure func(js.Value)) {
	var yes, no js.Func
	released := false
	release := func() {
		if released {
			return
		}
		released = true
		yes.Release()
		no.Release()
	}
	yes = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer release()
		var arg js.Value
		if len(args) > 0 {
			arg = args[0]
		}
		success(arg)
		return nil
	})
	no = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer release()
		var arg js.Value
		if len(args) > 0 {
			arg = args[0]
		}
		failure(arg)
		return nil
	})
	attached := false
	defer func() {
		if !attached {
			release()
		}
	}()
	promise.Call("then", yes, no)
	attached = true
}
