package overlay

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestApplySearchRowFocusAndNonClobberingDrawOver(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			ui.TakeTurn(t)
			modeSig := ui.NewSignal(mode)
			query := ui.NewSignal("")
			var rowEl, inputEl ui.Element
			var tok *theme.Tokens
			callerDrawOverCalls := 0

			tt := ui.NewTester(func() {
				tokReader := theme.Adopt(modeSig)
				tok = tokReader.Peek()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16), s.Gap(16),
					s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
				).Children(func() {
					rowEl = SearchRow(32, 6).Style(
						s.Width(120),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(func() s.Color { return tokReader.Get().Border.Control }),
					).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						callerDrawOverCalls++
					})
					rowEl.Children(func() {
						in := ui.TextInputBase(query)
						in.Label("Search").Style(s.Width(s.Fill), s.Height(s.Fill)).FocusRing(false)
						inputEl = in.Element
					})
					ApplySearchRowFocus(rowEl, 0)
					ui.ButtonBase().Style(s.Width(120), s.Height(24)).Label("Results").FocusRing(false)
				})
			}, 170, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			unfocused := tt.Image()
			wantRow, wantInput := rowEl.Bounds(), inputEl.Bounds()
			if callerDrawOverCalls == 0 {
				t.Fatal("ApplySearchRowFocus clobbered caller's DrawOver on row")
			}

			if err := tt.Click("Search"); err != nil {
				t.Fatal(err)
			}
			tt.Type("query")
			if query.Peek() != "query" || rowEl.Bounds() != wantRow || inputEl.Bounds() != wantInput {
				t.Fatalf("search focus changed text entry or layout: query=%q row=%v input=%v",
					query.Peek(), rowEl.Bounds(), inputEl.Bounds())
			}
			focused := tt.Image()
			if err := tt.Click("Results"); err != nil {
				t.Fatal(err)
			}
			blurred := tt.Image()

			// The single-ring focus cue paints flush along the row's top edge
			// across Light, Dark, and OLED without an outer gap ring.
			x := int(wantRow.X + wantRow.W/2)
			y := int(wantRow.Y) + 1
			if focused.RGBAAt(x, y) == blurred.RGBAAt(x, y) || unfocused.RGBAAt(x, y) != blurred.RGBAAt(x, y) {
				t.Fatalf("row edge did not acquire and clear its single-ring focus cue at (%d, %d)", x, y)
			}
			outerY := int(wantRow.Y) - int(tok.Focus.Offset+1)
			if focused.RGBAAt(x, outerY) != unfocused.RGBAAt(x, outerY) {
				t.Fatalf("search row painted stray outer gap ring at (%d, %d)", x, outerY)
			}

			// Live theme switch Light -> Black OLED updates focus cue style without remounting.
			if mode == theme.AppearanceLight {
				if err := tt.Click("Search"); err != nil {
					t.Fatal(err)
				}
				modeSig.Set(theme.AppearanceBlack)
				tt.Frame()
				oledY := int(wantRow.Y) + 1
				if tt.Image().RGBAAt(x, oledY) == unfocused.RGBAAt(x, oledY) {
					t.Fatal("live switch to OLED Black did not paint inner stroke focus cue")
				}
			}
		})
	}
}

func TestApplySearchRowFocusDynamicNativeThemedSiblingSubtrees(t *testing.T) {
	ui.TakeTurn(t)
	tokA := theme.Resolve(theme.AppearanceLight, false)
	nativeA := *ui.LightTheme()
	nativeA.Focus = s.RGB(220, 30, 30)
	nativeA.FocusRingWidth = 2
	nativeA.FocusRingOffset = 1
	nativeB := *ui.LightTheme()
	nativeB.Focus = s.RGB(20, 120, 235)
	nativeB.FocusRingWidth = 2
	nativeB.FocusRingOffset = 1
	nativeSig := ui.NewSignal(&nativeA)
	qA := ui.NewSignal("")
	qB := ui.NewSignal("")
	var rowA, rowB ui.Element

	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(24)).Children(func() {
			// Sibling A: explicit theme.WithTokens override.
			theme.WithTokens(ui.NewSignal(tokA), func() {
				ui.Box().Style(s.Padding(12), s.Background(tokA.Surface.Canvas)).Children(func() {
					rowA = SearchRow(32, 4).Style(s.Width(100))
					rowA.Children(func() {
						in := ui.TextInputBase(qA)
						in.Label("SearchA").Style(s.Width(s.Fill), s.Height(s.Fill)).FocusRing(false)
					})
					ApplySearchRowFocus(rowA, 0)
				})
			})
			// Sibling B: dynamic raw native ui.Themed(signal) subtree.
			ui.Themed(nativeSig).Style(s.Padding(12)).Children(func() {
				rowB = SearchRow(32, 4).Style(s.Width(100))
				rowB.Children(func() {
					in := ui.TextInputBase(qB)
					in.Label("SearchB").Style(s.Width(s.Fill), s.Height(s.Fill)).FocusRing(false)
				})
				ApplySearchRowFocus(rowB, 0)
			})
		})
	}, 320, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Focus SearchA: explicit WithTokens cue uses tokA.Focus.Ring on the row edge.
	if err := tt.Click("SearchA"); err != nil {
		t.Fatal(err)
	}
	bA := rowA.Bounds()
	pxA := tt.Image().RGBAAt(int(bA.X+bA.W/2), int(bA.Y)+1)
	if pxA.R == 220 && pxA.G == 30 && pxA.B == 30 {
		t.Fatalf("WithTokens sibling unexpectedly took raw native focus color: %v", pxA)
	}

	// Focus SearchB and flip nativeSig while SearchB stays focused.
	if err := tt.Click("SearchB"); err != nil {
		t.Fatal(err)
	}
	bB := rowB.Bounds()
	ringX, ringY := int(bB.X+bB.W/2), int(bB.Y)+1
	redRing := tt.Image().RGBAAt(ringX, ringY)
	if redRing.R < 180 || redRing.B > 80 {
		t.Fatalf("native Themed initial focus cue = %v, want red-dominant", redRing)
	}
	nativeSig.Set(&nativeB)
	tt.Frame()
	blueRing := tt.Image().RGBAAt(ringX, ringY)
	if blueRing.B < 180 || blueRing.R > 80 {
		t.Fatalf("native Themed toggled focus cue = %v, want blue-dominant (stale cached token)", blueRing)
	}
}

func TestPointerMoved(t *testing.T) {
	for _, tc := range []struct {
		x, y      float32
		tolerance float64
		moved     bool
	}{
		{10, 20, 0, false}, {10.0005, 20, 0, true},
		{10.5, 20.5, 1, false}, {11, 19, 1, false}, {11.5, 20.5, 1, true},
		{10.0005, 20, .001, false}, {9.998, 20, .001, true}, {10, 20.002, .001, true},
	} {
		if got := PointerMoved(tc.x, tc.y, 10, 20, tc.tolerance); got != tc.moved {
			t.Errorf("sample %+v: moved = %v", tc, got)
		}
	}
}

func TestInputHubCoexistsWithNativeObserveInputInBothOrders(t *testing.T) {
	for _, order := range []string{"native-first", "shared-first"} {
		t.Run(order, func(t *testing.T) {
			ui.TakeTurn(t)
			text := ui.NewSignal("")
			var nativeEvents []ui.InputKind
			var sharedMarks []bool
			var sharedExtra int
			var unsubExtra func()

			tt := ui.NewTester(func() {
				frame := ui.Row().Style(s.Width(240), s.Height(60))
				if order == "native-first" {
					frame.ObserveInput(func(ev ui.InputEvent) {
						nativeEvents = append(nativeEvents, ev.Kind)
					})
				}
				frame.Children(func() {
					hub := NewInputHub()
					var field *ui.TextInputElement
					hub.Wrap(func() {
						field = ui.TextInputBase(text)
						field.AutoFocus().Style(s.Width(200), s.Height(28))
					})
					TrackPreeditOn(field, hub, func(ev ui.InputEvent, marked bool) {
						if ev.Kind == ui.InputKeyDown {
							sharedMarks = append(sharedMarks, marked)
						}
					})
					unsubExtra = hub.Observe(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputText {
							sharedExtra++
						}
					})
				})
				if order == "shared-first" {
					frame.ObserveInput(func(ev ui.InputEvent) {
						nativeEvents = append(nativeEvents, ev.Kind)
					})
				}
			}, 240, 80)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			tt.Compose("ni", 2)
			tt.Key(ui.Ctrl, ui.KeyEnter)
			tt.Type("你")
			tt.Key(ui.Ctrl, ui.KeyEnter)
			if !slices.Equal(sharedMarks, []bool{true, false}) {
				t.Fatalf("%s: sharedMarks=%v, want [true false]", order, sharedMarks)
			}
			if sharedExtra != 1 {
				t.Fatalf("%s: sharedExtra=%d, want 1", order, sharedExtra)
			}
			if !slices.Contains(nativeEvents, ui.InputCompose) || !slices.Contains(nativeEvents, ui.InputText) {
				t.Fatalf("%s: native ObserveInput was clobbered: events=%v", order, nativeEvents)
			}

			// Unregistering a shared observer must leave native ObserveInput intact.
			unsubExtra()
			nativeEvents = nil
			tt.Type("!")
			if sharedExtra != 1 || !slices.Equal(nativeEvents, []ui.InputKind{ui.InputText}) {
				t.Fatalf("%s: after shared unregister: sharedExtra=%d native=%v", order, sharedExtra, nativeEvents)
			}
		})
	}
}

func TestHubReentrantUnregisterAndRegisterOrder(t *testing.T) {
	t.Run("InputHub", func(t *testing.T) {
		ui.TakeTurn(t)
		hub := NewInputHub()
		var order []string
		var unsubB func()
		tt := ui.NewTester(func() {
			hub.Observe(func(ev ui.InputEvent) {
				order = append(order, "A")
				if unsubB != nil {
					unsubB()
					unsubB = nil
					hub.Observe(func(ui.InputEvent) { order = append(order, "C") })
				}
			})
			unsubB = hub.Observe(func(ui.InputEvent) { order = append(order, "B") })
		}, 40, 40)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		hub.Dispatch(ui.InputEvent{Kind: ui.InputText})
		if !slices.Equal(order, []string{"A"}) {
			t.Fatalf("InputHub first dispatch = %v, want [A] (B skipped immediately, C deferred)", order)
		}
		order = nil
		hub.Dispatch(ui.InputEvent{Kind: ui.InputText})
		if !slices.Equal(order, []string{"A", "C"}) {
			t.Fatalf("InputHub second dispatch = %v, want [A C]", order)
		}
	})

	t.Run("HoverHub", func(t *testing.T) {
		ui.TakeTurn(t)
		hub := NewHoverHub()
		var order []string
		var unsubB func()
		tt := ui.NewTester(func() {
			hub.Subscribe(func(bool) {
				order = append(order, "A")
				if unsubB != nil {
					unsubB()
					unsubB = nil
					hub.Subscribe(func(bool) { order = append(order, "C") })
				}
			})
			_, unsubB = hub.Subscribe(func(bool) { order = append(order, "B") })
		}, 40, 40)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		hub.Dispatch(true)
		if !slices.Equal(order, []string{"A"}) {
			t.Fatalf("HoverHub first dispatch = %v, want [A]", order)
		}
		order = nil
		hub.Dispatch(false)
		if !slices.Equal(order, []string{"A", "C"}) {
			t.Fatalf("HoverHub second dispatch = %v, want [A C]", order)
		}
	})

	t.Run("anchorProbe", func(t *testing.T) {
		ui.TakeTurn(t)
		var probe *anchorProbe
		var winCtx *ui.Context
		var order []string
		var unsubA, unsubB, unsubC func()
		tt := ui.NewTester(func() {
			winCtx = ui.Current()
			host := ui.Box().Style(s.Width(40), s.Height(20))
			probe = ensureAnchorProbe(winCtx, host)
		}, 80, 40)
		t.Cleanup(func() {
			if unsubA != nil {
				unsubA()
			}
			if unsubB != nil {
				unsubB()
			}
			if unsubC != nil {
				unsubC()
			}
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		unsubA = probe.listen(winCtx, func(bool) {
			order = append(order, "A")
			if unsubB != nil {
				unsubB()
				unsubB = nil
				unsubC = probe.listen(winCtx, func(bool) { order = append(order, "C") })
			}
		})
		unsubB = probe.listen(winCtx, func(bool) { order = append(order, "B") })

		probe.notify(false)
		if !slices.Equal(order, []string{"A"}) {
			t.Fatalf("anchorProbe first notify = %v, want [A]", order)
		}
		order = nil
		probe.notify(false)
		if !slices.Equal(order, []string{"A", "C"}) {
			t.Fatalf("anchorProbe second notify = %v, want [A C]", order)
		}
	})

	t.Run("scopeKeyHub", func(t *testing.T) {
		ui.TakeTurn(t)
		var order []string
		var unsubB func()
		var winCtx *ui.Context
		var scope ui.Element
		tt := ui.NewTester(func() {
			winCtx = ui.Current()
			scope = ui.Button("Scope").AutoFocus().Style(s.Width(80), s.Height(28))
			// Register B first, then A (LIFO dispatch runs A before B).
			unsubB = registerScopeKey(winCtx, scope, func(ui.KeyEvent) bool {
				order = append(order, "B")
				return false
			})
			registerScopeKey(winCtx, scope, func(ui.KeyEvent) bool {
				order = append(order, "A")
				if unsubB != nil {
					unsubB()
					unsubB = nil
					registerScopeKey(winCtx, scope, func(ui.KeyEvent) bool {
						order = append(order, "C")
						return false
					})
				}
				return false
			})
		}, 120, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Key(0, ui.KeyDown)
		if !slices.Equal(order, []string{"A"}) {
			t.Fatalf("scopeKeyHub first key = %v, want [A]", order)
		}
		order = nil
		tt.Key(0, ui.KeyDown)
		if !slices.Equal(order, []string{"C", "A"}) {
			t.Fatalf("scopeKeyHub second key = %v, want [C A] (LIFO with newly added C)", order)
		}
	})
}

func TestOnShortcutReusesSingleScopeHandlerWithoutAccumulation(t *testing.T) {
	ui.TakeTurn(t)
	showSearch := ui.NewSignal(false)
	text := ui.NewSignal("")
	var winCtx *ui.Context
	var scope ui.Element
	nativeKeys := 0
	shortcutHits := 0

	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		scope = ui.Column().Style(s.Width(240), s.Height(80))
		scope.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyF2 {
				nativeKeys++
				return true
			}
			return false
		})
		scope.Children(func() {
			ui.Button("Host").AutoFocus()
			ui.Show(showSearch, func() {
				hub := NewInputHub()
				var field *ui.TextInputElement
				hub.Wrap(func() {
					field = ui.TextInputBase(text)
					field.AutoFocus().Style(s.Width(180), s.Height(28))
				})
				tr := TrackPreedit(field, hub)
				tr.OnShortcut(scope, 0, ui.KeyEscape, func() { shortcutHits++ })
			})
		})
	}, 260, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	for i := range 20 {
		showSearch.Set(true)
		tt.Frame()
		if got := scopeKeyEntryCount(winCtx, scope); got != 1 {
			t.Fatalf("cycle %d mounted: scopeKeyEntryCount = %d, want 1", i, got)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyF2)
		showSearch.Set(false)
		tt.Frame()
		if got := scopeKeyEntryCount(winCtx, scope); got != 0 {
			t.Fatalf("cycle %d unmounted: scopeKeyEntryCount = %d, want 0", i, got)
		}
	}
	if shortcutHits != 20 || nativeKeys != 20 {
		t.Fatalf("after 20 cycles: shortcutHits=%d nativeKeys=%d, want 20,20", shortcutHits, nativeKeys)
	}
}

func TestTrackPreeditShortcutsComposingAndRetire(t *testing.T) {
	ui.TakeTurn(t)
	text := ui.NewSignal("")
	var escapes, tabs, submits int
	var cancelEscape func()
	var tracker *PreeditTracker
	var beforeKey func()

	tt := ui.NewTester(func() {
		outer := ui.Column().Style(s.Width(240), s.Height(80))
		outer.ObserveInput(func(ev ui.InputEvent) {
			if fn := beforeKey; ev.Kind == ui.InputKeyDown && fn != nil {
				beforeKey = nil
				fn()
			}
		})
		outer.Children(func() {
			hub := NewInputHub()
			var in *ui.TextInputElement
			hub.Wrap(func() {
				in = ui.TextInputBase(text)
				in.AutoFocus().Style(s.Width(200), s.Height(28))
			})
			tracker = TrackPreedit(in, hub)
			cancelEscape = tracker.OnShortcut(in.Element, 0, ui.KeyEscape, func() { escapes++ })
			tracker.OnShortcut(in.Element, 0, ui.KeyTab, func() { tabs++ })
			in.OnSubmit(func() { submits++ })
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// While composing, Escape and Tab shortcuts are suppressed without firing.
	tt.Compose("ni", 2)
	if !tracker.Marked() || !tracker.MarkedReader().Peek() {
		t.Fatal("tracker did not report active composition")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	if escapes != 0 || tabs != 0 {
		t.Fatalf("shortcuts fired during composition: escapes=%d tabs=%d", escapes, tabs)
	}

	// Composition arriving in an outer observer immediately before Escape is also suppressed.
	tt.Compose("", 0)
	beforeKey = func() { tt.Compose("ni", 2) }
	tt.Key(0, ui.KeyEscape)
	if escapes != 0 {
		t.Fatalf("Escape fired during same-event composition: escapes=%d", escapes)
	}

	// Committing text clears composition; ordinary Escape, Tab, and Enter then work.
	tt.Type("你")
	if tracker.Marked() || text.Peek() != "你" {
		t.Fatalf("commit left marked=%v text=%q", tracker.Marked(), text.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if escapes != 1 || tabs != 1 || submits != 1 {
		t.Fatalf("ordinary keys after commit: escapes=%d tabs=%d submits=%d, want 1,1,1", escapes, tabs, submits)
	}

	// Native edit command on non-empty text clears composition state cleanly.
	tt.Compose("hao", 3)
	tt.Command("selectAll")
	if tracker.Marked() {
		t.Fatal("native selectAll command did not clear composition mark")
	}

	// Canceling Escape shortcut stops claiming it.
	cancelEscape()
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatalf("canceled Escape shortcut still fired: escapes=%d", escapes)
	}
}

func TestTrackPreeditCoalescedSubmitAndRoutedEscapeSequence(t *testing.T) {
	ui.TakeTurn(t)
	text := ui.NewSignal("")
	var beforeKey func()
	var marks []bool
	var submits, escapes int

	tt := ui.NewTester(func() {
		outer := ui.Column().Style(s.Width(240), s.Height(80))
		outer.ObserveInput(func(ev ui.InputEvent) {
			if fn := beforeKey; ev.Kind == ui.InputKeyDown && fn != nil {
				beforeKey = nil
				fn()
			}
		})
		outer.Children(func() {
			hub := NewInputHub()
			var in *ui.TextInputElement
			hub.Wrap(func() {
				in = ui.TextInputBase(text)
				in.AutoFocus().Style(s.Width(200), s.Height(28))
			})
			tr := TrackPreedit(in, hub)
			tr.OnShortcut(in.Element, 0, ui.KeyEscape, func() { escapes++ })
			in.OnTextKey(func(k ui.TextKey) bool {
				marked := tr.Composing(k)
				marks = append(marks, marked)
				return marked
			})
			in.OnSubmit(func() { submits++ })
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Same-event composition + Enter must suppress submit.
	beforeKey = func() { tt.Compose("ni", 2) }
	tt.Key(ui.Shift, ui.KeyEnter)
	if submits != 0 {
		t.Fatal("Shift+Enter submitted during composition")
	}
	tt.Compose("", 0)
	beforeKey = func() { tt.Compose("ni", 2) }
	tt.Key(0, ui.KeyEnter)
	if submits != 0 {
		t.Fatalf("Enter during same-event composition submitted: submits=%d", submits)
	}
	// Canceling composition and navigating must not trigger a delayed submit.
	tt.Compose("", 0)
	tt.Key(0, ui.KeyDown)
	if submits != 0 {
		t.Fatalf("navigation after cancel submitted: submits=%d", submits)
	}
	// Ordinary Enter now submits.
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("ordinary Enter after cancel did not submit: submits=%d", submits)
	}

	// Routed Escape: suppressed while composing, unmodified Escape after commit
	// fires once, and Shift+Escape does not match unmodified Escape.
	beforeKey = func() { tt.Compose("ni", 2) }
	tt.Key(0, ui.KeyEscape)
	tt.Type("你")
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Shift, ui.KeyEscape)
	if escapes != 1 || text.Peek() != "你" {
		t.Fatalf("routed Escape sequence: escapes=%d text=%q marks=%v", escapes, text.Peek(), marks)
	}
}

func TestTrackPreeditOnFrameCoexistsWithFieldObserverAndTypedNil(t *testing.T) {
	ui.TakeTurn(t)
	value := ui.NewSignal("seed")
	var seen, fieldSaw []bool
	var nilInput *ui.TextInputElement

	tt := ui.NewTester(func() {
		// Typed-nil and zero TextField must never panic.
		nilTracker := TrackPreedit(nilInput, nil)
		if nilTracker.Marked() || nilTracker.MarkedReader().Peek() {
			t.Error("nil tracker unexpectedly marked")
		}
		nilSrc := TrackEditSourceOn(nilInput, nil, nil)
		if nilSrc.ConsumeDirectChar() {
			t.Error("nil edit source unexpectedly reported direct char")
		}

		frame := ui.Row().Style(s.Width(240), s.Height(60))
		frame.Children(func() {
			hub := NewInputHub()
			var field *ui.TextInputElement
			hub.Wrap(func() {
				field = ui.TextInputBase(value)
				field.AutoFocus().Style(s.Width(200), s.Height(28))
			})
			TrackPreeditOn(field, hub, func(ev ui.InputEvent, marked bool) {
				if ev.Kind == ui.InputKeyDown {
					seen = append(seen, marked)
				}
			})
			hub.Observe(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown {
					fieldSaw = append(fieldSaw, true)
				}
			})
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	// Native selectAll on non-empty text cancels composition without committing preedit.
	tt.Command("selectAll")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if want := []bool{true, false}; !slices.Equal(seen, want) || len(fieldSaw) != 2 || value.Peek() != "seed" {
		t.Fatalf("surface marks=%v fieldSaw=%v text=%q", seen, fieldSaw, value.Peek())
	}
	// Committing composition via Type updates value and keeps both observers active.
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Type("你")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if want := []bool{true, false, true, false}; !slices.Equal(seen, want) || len(fieldSaw) != 4 || value.Peek() != "你" {
		t.Fatalf("after commit: marks=%v fieldSaw=%v text=%q", seen, fieldSaw, value.Peek())
	}
}

func TestPreeditAndTextKeyComposingState(t *testing.T) {
	ui.TakeTurn(t)
	draft := ui.NewSignal("")
	calls := 0
	var gotStates []struct{ marked, live bool }
	snapshot := false

	tt := ui.NewTester(func() {
		in := ui.TextInputBase(draft)
		in.AutoFocus().Style(s.Width(200), s.Height(28))
		in.OnTextKey(func(chord ui.TextKey) bool {
			calls++
			marked, live := TextKeyComposingState(chord, snapshot)
			gotStates = append(gotStates, struct{ marked, live bool }{marked, live})

			enter := chord
			enter.Mods = 0
			escape := enter
			escape.Key = ui.KeyEscape
			for _, want := range []bool{false, true} {
				pending := TextKeyComposing(enter, want)
				if TakePreeditSubmit(&pending) != want || TakePreeditSubmit(&pending) {
					t.Errorf("snapshot=%t: incorrect Enter suppression", want)
				}
				if TextKeyComposing(chord, want) != want || TextKeyComposing(escape, want) != want {
					t.Errorf("snapshot=%t: inconsistent composition fallback", want)
				}
			}
			return true
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Key(ui.Ctrl, ui.KeyEnter)
	snapshot = true
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("received %d text keys, want 2", calls)
	}
	if len(gotStates) != 2 || gotStates[0].marked || !gotStates[1].marked {
		t.Fatalf("unexpected TextKeyComposingState sequence: %+v", gotStates)
	}
	if TakePreeditSubmit(nil) {
		t.Fatal("TakePreeditSubmit(nil) should return false")
	}
}

func TestTrackEditSourceOn(t *testing.T) {
	ui.TakeTurn(t)
	text := ui.NewSignal("")
	var observed, changes []bool

	tt := ui.NewTester(func() {
		hub := NewInputHub()
		hub.Wrap(func() {
			field := ui.TextInputBase(text)
			field.AutoFocus().Style(s.Width(200), s.Height(28))
			src := TrackEditSourceOn(field, hub, func(ev ui.InputEvent, _, direct bool) {
				if ev.Kind == ui.InputText {
					observed = append(observed, direct)
				}
			})
			field.OnChange(func() {
				changes = append(changes, src.ConsumeDirectChar())
			})
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Type("/")
	tt.Type("ab")
	tt.Compose("a", 1)
	tt.Compose("", 0)
	tt.Frame()
	tt.Type("/")
	tt.SetClipboard("/")
	tt.Command("paste")
	tt.Command("pasteAndMatchStyle")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Type("x")

	if want := []bool{true, false, false, true}; !slices.Equal(observed, want) {
		t.Errorf("text sources %v, want %v", observed, want)
	}
	if want := []bool{true, false, false, false, false, false, true}; !slices.Equal(changes, want) {
		t.Errorf("change sources %v, want %v (text %q)", changes, want, text.Peek())
	}
}

func TestEditSourceAfterCompositionEnd(t *testing.T) {
	for _, tc := range []struct {
		boundary string
		direct   bool
	}{
		{"same batch", false}, {"intervening change", false}, {"duplicate end", false},
		{"pointer", true}, {"key", true}, {"command", true}, {"focus", true},
		{"disabled", true}, {"remount", true}, {"native mark", true},
	} {
		t.Run(tc.boundary, func(t *testing.T) {
			ui.TakeTurn(t)
			text := ui.NewSignal("")
			mounted := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			var observed, changes []bool
			var hubWrap ui.Element

			tt := ui.NewTester(func() {
				ui.Show(mounted, func() {
					hub := NewInputHub()
					var field *ui.TextInputElement
					hubWrap = hub.Wrap(func() {
						field = ui.TextInputBase(text)
						field.Label("Path").AutoFocus().Style(s.Width(200), s.Height(28)).Disabled(disabled)
					})
					src := TrackEditSourceOn(field, hub, func(ev ui.InputEvent, _, direct bool) {
						if ev.Kind == ui.InputText {
							observed = append(observed, direct)
						}
					})
					field.OnChange(func() { changes = append(changes, src.ConsumeDirectChar()) })
				})
			}, 240, 80)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			end := func() {
				tt.Compose("a", 1)
				tt.Compose("", 0)
			}
			if tc.boundary == "intervening change" {
				tt.Type("x")
				if len(changes) != 1 || !changes[0] {
					t.Fatalf("expected one direct change before composition end, got %v", changes)
				}
			}
			end()
			switch tc.boundary {
			case "same batch":
				tt.Type("/")
			case "duplicate end":
				tt.Compose("", 0)
			case "pointer":
				if err := tt.Click("Path"); err != nil {
					t.Fatal(err)
				}
			case "key":
				tt.Key(0, ui.KeyEnd)
			case "command":
				tt.Command("copy")
			case "focus":
				tt.SetWindowActive(false)
				tt.SetWindowActive(true)
				tt.Key(0, ui.KeyEscape)
				if err := tt.Focus("Path"); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				disabled.Set(true)
				tt.Frame()
				tt.Frame()
				disabled.Set(false)
				tt.Frame()
				if err := tt.Focus("Path"); err != nil {
					t.Fatal(err)
				}
			case "remount":
				mounted.Set(false)
				tt.Frame()
				mounted.Set(true)
				tt.Frame()
				if err := tt.Focus("Path"); err != nil {
					t.Fatal(err)
				}
			case "native mark":
				// Even if surface observation temporarily stops while a new native
				// composition starts and ends, Watch on Composing() clears endedCompose.
				hubWrap.ObserveInput(nil)
				end()
				mounted.Set(false)
				tt.Frame()
				mounted.Set(true)
				tt.Frame()
				if err := tt.Focus("Path"); err != nil {
					t.Fatal(err)
				}
			}
			if tc.boundary != "same batch" {
				observed, changes = nil, nil
				tt.Type("/")
			}
			want := []bool{tc.direct}
			if !slices.Equal(observed, want) || !slices.Equal(changes, want) {
				t.Fatalf("text sources %v, change sources %v, want %v", observed, changes, want)
			}
		})
	}
}

func TestEditSourceUsesOnePreeditProbe(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		field := ui.Box().Style(s.Width(60), s.Height(24))
		TrackEditSourceOn(field, NewInputHub(), nil)
		probe := ensureAnchorProbe(ui.Current(), field)
		if probe == nil || len(probe.listeners) != 1 {
			t.Error("edit source must share the preedit probe listener")
		}
	}, 120, 60)
	defer tt.Close()
	tt.Frame()
	internaltest.AssertClean(t, tt)
}

func TestPreeditSharedHubTracksOnlyFocusedField(t *testing.T) {
	ui.TakeTurn(t)
	var a, b *ui.TextInputElement
	var first, second *PreeditTracker
	events, escapes := 0, 0
	tt := ui.NewTester(func() {
		hub := NewInputHub()
		hub.Wrap(func() {
			ui.Column().Children(func() {
				a = ui.TextInputBase(ui.NewSignal(""))
				first = TrackPreeditOn(a, hub, func(ev ui.InputEvent, _ bool) {
					if ev.Kind == ui.InputCompose {
						events++
					}
				})
				first.OnShortcut(a.Element, 0, ui.KeyEscape, func() { escapes++ })
				b = ui.TextInputBase(ui.NewSignal(""))
				second = TrackPreedit(b, hub)
			})
		})
	}, 200, 120)
	defer tt.Close()
	b.Focus()
	tt.Frame()
	tt.Compose("ni", 2)
	if !second.Marked() || first.MarkedReader().Peek() || events != 0 {
		t.Errorf("composition leaked across fields: first=%v second=%v events=%d", first.Marked(), second.Marked(), events)
	}
	a.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if first.Marked() || second.Marked() || escapes != 1 {
		t.Fatalf("after focus transfer: first=%v second=%v escapes=%d", first.Marked(), second.Marked(), escapes)
	}
	internaltest.AssertClean(t, tt)
}

func TestSearchFocusInsideOpacityGroup(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(100), s.Top(60), s.Size(120, 32), s.Opacity(.5)).Children(func() {
			row := SearchRow(32, 6).Style(s.Width(120), s.BorderWidth(1))
			row.Children(func() { ui.TextInputBase(ui.NewSignal("")).Label("Query").FocusRing(false).Style(s.Size(s.Fill)) })
			ApplySearchRowFocus(row, 0)
		})
	}, 260, 140)
	defer tt.Close()
	before := tt.Image().RGBAAt(160, 61)
	if err := tt.Click("Query"); err != nil {
		t.Fatal(err)
	}
	if tt.Image().RGBAAt(160, 61) == before {
		t.Error("focus did not change the top edge of the group")
	}
}

func TestPreeditRejectedByEditor(t *testing.T) {
	ui.TakeTurn(t)
	var tr *PreeditTracker
	calls := 0
	tt := ui.NewTester(func() {
		hub := NewInputHub()
		hub.Wrap(func() {
			in := ui.TextInputBase(ui.NewSignal(""))
			in.ReadOnly(true).AutoFocus().Style(s.Size(180, 32))
			tr = TrackPreedit(in, hub)
			tr.OnShortcut(in.Element, 0, ui.KeyEscape, func() { calls++ })
		})
	}, 220, 80)
	defer tt.Close()
	tt.Compose("ni", 2)
	tt.Frame()
	if tr.Marked() || tr.MarkedReader().Peek() {
		t.Error("rejected preedit remained active")
	}
	tt.Key(0, ui.KeyEscape)
	if calls != 1 {
		t.Error("rejected preedit swallowed escape")
	}
}

func TestScrollBodyKeyAccumulatesBeforeFrame(t *testing.T) {
	ui.TakeTurn(t)
	scroll := ui.NewScrollState()
	var body ui.Element
	tt := ui.NewTester(func() {
		body = ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll)
		body.Children(func() { ui.Box().Style(s.Height(500), s.NoShrink(true)) })
	}, 200, 180)
	defer tt.Close()
	tt.Frame()
	for range 2 {
		ScrollBodyKey(ui.KeyEvent{Key: ui.KeyDown}, body, scroll)
	}
	tt.Frame()
	if got := scroll.Y(); got != 80 {
		t.Fatalf("two Down keys scrolled %v, want 80", got)
	}
}
