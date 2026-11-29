//go:build js && wasm

package gallery

import (
	"syscall/js"
	"testing"
	"time"
)

func TestBrowserMicrophonePromiseAndRelease(t *testing.T) {
	g := js.Global()
	object, promise := g.Get("Object"), g.Get("Promise")
	var functions []js.Func
	fn := func(f func([]js.Value) any) js.Func {
		v := js.FuncOf(func(_ js.Value, args []js.Value) any { return f(args) })
		functions = append(functions, v)
		return v
	}
	set := func(name string, value any) {
		old := object.Call("getOwnPropertyDescriptor", g, name)
		object.Call("defineProperty", g, name, map[string]any{"value": value, "configurable": true, "writable": true})
		t.Cleanup(func() {
			if old.IsUndefined() {
				g.Delete(name)
			} else {
				object.Call("defineProperty", g, name, old)
			}
		})
	}
	t.Cleanup(func() {
		for _, f := range functions {
			f.Release()
		}
	})
	noop := fn(func([]js.Value) any { return nil })
	set("addEventListener", noop)
	set("removeEventListener", noop)
	set("document", map[string]any{"hidden": false, "addEventListener": noop, "removeEventListener": noop})
	// Node timers return objects; the browser API returns numeric IDs.
	interval, clearInterval := g.Get("setInterval"), g.Get("clearInterval")
	timers := map[int]js.Value{}
	nextTimer := 0
	set("setInterval", fn(func(args []js.Value) any {
		nextTimer++
		timers[nextTimer] = interval.Invoke(args[0], args[1])
		return nextTimer
	}))
	set("clearInterval", fn(func(args []js.Value) any {
		clearInterval.Invoke(timers[args[0].Int()])
		delete(timers, args[0].Int())
		return nil
	}))
	var resolve js.Value
	set("navigator", map[string]any{"mediaDevices": map[string]any{"getUserMedia": fn(func([]js.Value) any {
		return promise.New(fn(func(args []js.Value) any { resolve = args[0]; return nil }))
	})}})
	closed, stopped, connected := 0, 0, 0
	stoppedSignal := make(chan struct{}, 4)
	track := map[string]any{
		"stop":             fn(func([]js.Value) any { stopped++; stoppedSignal <- struct{}{}; return nil }),
		"addEventListener": noop, "removeEventListener": noop,
	}
	stream := js.ValueOf(map[string]any{
		"getTracks":      fn(func([]js.Value) any { return []any{track} }),
		"getAudioTracks": fn(func([]js.Value) any { return []any{track} }),
	})
	set("AudioContext", fn(func([]js.Value) any {
		context := object.New()
		context.Set("state", "running")
		context.Set("resume", fn(func([]js.Value) any { return promise.Call("resolve") }))
		context.Set("close", fn(func([]js.Value) any { closed++; context.Set("state", "closed"); return promise.Call("resolve") }))
		context.Set("createMediaStreamSource", fn(func([]js.Value) any {
			return map[string]any{"connect": fn(func([]js.Value) any { connected++; return nil }), "disconnect": noop}
		}))
		context.Set("createAnalyser", fn(func([]js.Value) any {
			return map[string]any{"getFloatTimeDomainData": fn(func(args []js.Value) any { args[0].Call("fill", .1); return nil })}
		}))
		return context
	}))
	wait := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("browser microphone callback did not settle")
		}
	}
	open := availableMicrophone()
	ready := make(chan struct{}, 2)
	level := make(chan struct{}, 2)
	cb := microphoneCallbacks{
		ready: func() { ready <- struct{}{} },
		level: func(v float32) {
			if v < .7 || v > .8 {
				t.Errorf("browser PCM did not reach the level meter: %v", v)
			}
			level <- struct{}{}
		},
		failed: func(key string) { t.Errorf("unexpected capture failure: %s", key) },
	}
	cancel := open(cb)
	cancel()
	blocked := ""
	open(microphoneCallbacks{failed: func(key string) { blocked = key }})()
	if blocked != "MicPending" {
		t.Fatal("cancelled permission prompt allowed unbounded new requests")
	}
	resolve.Invoke(stream)
	wait(stoppedSignal)
	if len(ready) != 0 || connected != 0 || closed != 1 || stopped != 1 {
		t.Fatal("a late grant started audio or retained its device")
	}
	cancel = open(cb)
	resolve.Invoke(stream)
	wait(ready)
	wait(level)
	cancel()
	cancel()
	if closed != 2 || stopped != 2 || connected != 1 || len(timers) != 0 {
		t.Fatalf("capture did not release exactly once: closed=%d stopped=%d connected=%d timers=%d", closed, stopped, connected, len(timers))
	}
}

func TestBrowserMicrophoneRejectionSyncThenableAndIntervalFailure(t *testing.T) {
	g := js.Global()
	object, promise := g.Get("Object"), g.Get("Promise")
	var functions []js.Func
	fn := func(f func([]js.Value) any) js.Func {
		v := js.FuncOf(func(_ js.Value, args []js.Value) any { return f(args) })
		functions = append(functions, v)
		return v
	}
	set := func(name string, value any) {
		old := object.Call("getOwnPropertyDescriptor", g, name)
		object.Call("defineProperty", g, name, map[string]any{"value": value, "configurable": true, "writable": true})
		t.Cleanup(func() {
			if old.IsUndefined() {
				g.Delete(name)
			} else {
				object.Call("defineProperty", g, name, old)
			}
		})
	}
	t.Cleanup(func() {
		for _, f := range functions {
			f.Release()
		}
	})

	noop := fn(func([]js.Value) any { return nil })
	set("addEventListener", noop)
	set("removeEventListener", noop)
	set("document", map[string]any{"hidden": false, "addEventListener": noop, "removeEventListener": noop})

	// 1. Primitive rejection must not panic and must clear requestPending.
	t.Run("primitive rejection", func(t *testing.T) {
		var rejectFn js.Value
		set("navigator", map[string]any{"mediaDevices": map[string]any{"getUserMedia": fn(func([]js.Value) any {
			return promise.New(fn(func(args []js.Value) any { rejectFn = args[1]; return nil }))
		})}})
		set("AudioContext", fn(func([]js.Value) any {
			ctx := object.New()
			ctx.Set("state", "running")
			ctx.Set("resume", fn(func([]js.Value) any { return promise.Call("resolve") }))
			ctx.Set("close", fn(func([]js.Value) any { ctx.Set("state", "closed"); return promise.Call("resolve") }))
			return ctx
		}))

		open := availableMicrophone()
		failed := make(chan string, 2)
		open(microphoneCallbacks{
			ready:  func() {},
			level:  func(float32) {},
			failed: func(key string) { failed <- key },
		})
		rejectFn.Invoke("denied-string")
		select {
		case key := <-failed:
			if key != "MicFailed" {
				t.Fatalf("primitive rejection key = %q, want MicFailed", key)
			}
		case <-time.After(time.Second):
			t.Fatal("primitive rejection did not deliver failure callback")
		}

		// Latch must be clear so a subsequent open can proceed instead of reporting MicPending.
		open(microphoneCallbacks{
			ready:  func() {},
			level:  func(float32) {},
			failed: func(key string) { failed <- key },
		})
		rejectFn.Invoke(js.Null())
		select {
		case key := <-failed:
			if key != "MicFailed" {
				t.Fatalf("null rejection key = %q, want MicFailed", key)
			}
		case <-time.After(time.Second):
			t.Fatal("null rejection did not deliver failure callback")
		}
	})

	// 2. Synchronous thenable settlement must not leave requestPending wedged.
	t.Run("sync settlement", func(t *testing.T) {
		syncThenable := func(settle func(yes, no js.Value)) any {
			return map[string]any{
				"then": fn(func(args []js.Value) any {
					settle(args[0], args[1])
					return nil
				}),
			}
		}
		set("navigator", map[string]any{"mediaDevices": map[string]any{"getUserMedia": fn(func([]js.Value) any {
			return syncThenable(func(_, no js.Value) {
				errObj := object.New()
				errObj.Set("name", "NotAllowedError")
				no.Invoke(errObj)
			})
		})}})
		set("AudioContext", fn(func([]js.Value) any {
			ctx := object.New()
			ctx.Set("state", "running")
			ctx.Set("resume", fn(func([]js.Value) any { return promise.Call("resolve") }))
			ctx.Set("close", fn(func([]js.Value) any { ctx.Set("state", "closed"); return promise.Call("resolve") }))
			return ctx
		}))

		open := availableMicrophone()
		for attempt := range 2 {
			got := ""
			open(microphoneCallbacks{
				ready:  func() {},
				level:  func(float32) {},
				failed: func(key string) { got = key },
			})
			if got != "MicDenied" {
				t.Fatalf("attempt %d: sync rejection key = %q, want MicDenied", attempt, got)
			}
		}
	})

	// 3. Synchronous settlement followed by throwing from .then() must not double-release js.Func or wedge requestPending.
	t.Run("sync settlement plus throw", func(t *testing.T) {
		throwThen := g.Get("Function").New("yes", "no", "no('boom'); throw new Error('then-threw');")
		set("navigator", map[string]any{"mediaDevices": map[string]any{"getUserMedia": fn(func([]js.Value) any {
			return map[string]any{"then": throwThen}
		})}})
		set("AudioContext", fn(func([]js.Value) any {
			ctx := object.New()
			ctx.Set("state", "running")
			ctx.Set("resume", fn(func([]js.Value) any { return promise.Call("resolve") }))
			ctx.Set("close", fn(func([]js.Value) any { ctx.Set("state", "closed"); return promise.Call("resolve") }))
			return ctx
		}))

		open := availableMicrophone()
		for attempt := range 2 {
			got := ""
			open(microphoneCallbacks{
				ready:  func() {},
				level:  func(float32) {},
				failed: func(key string) { got = key },
			})
			if got != "MicFailed" {
				t.Fatalf("attempt %d: sync-settle+throw key = %q, want MicFailed", attempt, got)
			}
		}
	})

	// 4. setInterval setup failure must still release m.tick in close().
	t.Run("setInterval failure releases tick", func(t *testing.T) {
		throwInterval := g.Get("Function").New("throw new Error('interval-failed');")
		set("setInterval", throwInterval)
		set("clearInterval", noop)

		track := map[string]any{
			"readyState":       "live",
			"stop":             noop,
			"addEventListener": noop, "removeEventListener": noop,
		}
		stream := js.ValueOf(map[string]any{
			"getTracks":      fn(func([]js.Value) any { return []any{track} }),
			"getAudioTracks": fn(func([]js.Value) any { return []any{track} }),
		})
		ctx := object.New()
		ctx.Set("state", "running")
		ctx.Set("close", fn(func([]js.Value) any { ctx.Set("state", "closed"); return promise.Call("resolve") }))
		ctx.Set("createMediaStreamSource", fn(func([]js.Value) any {
			return map[string]any{"connect": noop, "disconnect": noop}
		}))
		ctx.Set("createAnalyser", fn(func([]js.Value) any {
			return map[string]any{"getFloatTimeDomainData": noop}
		}))

		got := ""
		m := &browserMicrophone{
			callbacks: microphoneCallbacks{
				ready:  func() {},
				level:  func(float32) {},
				failed: func(key string) { got = key },
			},
			context: ctx,
			stream:  stream,
			running: true,
		}
		m.guard(m.activate)
		if !m.closed || got != "MicFailed" {
			t.Fatalf("setInterval failure did not close cleanly: closed=%v key=%q", m.closed, got)
		}
		if m.tick.Value.Truthy() {
			t.Fatal("m.tick was not released after setInterval failure")
		}
	})
}
