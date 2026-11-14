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
