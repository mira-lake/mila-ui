package dropzone_test

import (
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestViewDropAndPasteCancelOnUnavailableOrUnmount(t *testing.T) {
	modes := []string{"disabled", "ancestor-disabled", "hidden", "window-hidden", "offscreen", "unmounted"}
	inputs := []string{"drop", "paste"}

	for _, input := range inputs {
		for _, mode := range modes {
			t.Run(input+"/"+mode, func(t *testing.T) {
				p := blockPreparation(t)
				release := sync.OnceFunc(func() { close(p.release) })
				st := dropzone.NewState()
				t.Cleanup(func() {
					release()
					st.Close()
					st.FlushAsync()
				})

				scroll := ui.NewScrollState()
				mounted := ui.NewSignal(true)
				rootDisabled := ui.NewSignal(false)
				ancestorDisabled := ui.NewSignal(false)
				hidden := ui.NewSignal(false)
				changes := 0
				uploads := 0

				tt := testkit.New(t, func() {
					ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).TrackScroll(scroll).Children(func() {
						ui.Column().Style(s.Width(s.Fill)).
							Disabled(ancestorDisabled).
							Hidden(hidden).
							Children(func() {
								ui.Show(mounted.Get, func() {
									dropzone.View(st, dropzone.Options{
										Label:    prop.Str("Attachments"),
										OnChange: func([]dropzone.ItemSummary) { changes++ },
										OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
											uploads++
											return nil
										},
									}).Disabled(rootDisabled)
								})
							})
						ui.Box().Style(s.Height(900))
					})
				}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				dir := t.TempDir()
				imgPath := writeTempFile(t, dir, "blocked.png", []byte("mila-dz-test"))

				switch input {
				case "drop":
					dropPreparation(t, tt, imgPath)
				case "paste":
					btn := tt.MustAccessByRole(ui.RoleButton, "Attachments")
					tt.MoveTo(btn.Bounds.Center())
					tt.Frame()
					clip, err := transfer.FileData(imgPath)
					if err != nil {
						t.Fatal(err)
					}
					tt.SetClipboardData(clip)
					tt.Key(ui.Cmd, ui.KeyV)
				}

				<-p.started

				switch mode {
				case "disabled":
					rootDisabled.Set(true)
					tt.Frame()
				case "ancestor-disabled":
					ancestorDisabled.Set(true)
					tt.Frame()
				case "hidden":
					hidden.Set(true)
					tt.Frame()
				case "window-hidden":
					tt.SetWindowHidden(true)
				case "offscreen":
					scroll.ScrollTo(0, scroll.MaxY())
					tt.Frame()
				case "unmounted":
					mounted.Set(false)
					tt.Frame()
				}

				release()
				st.FlushAsync()
				tt.Frame()

				if st.Len() != 0 || changes != 0 || uploads != 0 || st.PendingAsync() || st.OwnedThumbnailCount() != 0 {
					t.Fatalf("%s/%s committed after view became unavailable: len=%d changes=%d uploads=%d pending=%t thumbs=%d",
						input, mode, st.Len(), changes, uploads, st.PendingAsync(), st.OwnedThumbnailCount())
				}
			})
		}
	}
}

func TestViewReenableCancelsPriorBatchAndAcceptsFreshDrop(t *testing.T) {
	p := blockPreparation(t)
	release := sync.OnceFunc(func() { close(p.release) })
	st := dropzone.NewState()
	t.Cleanup(func() {
		release()
		st.Close()
		st.FlushAsync()
	})

	disabled := ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{
			Label:    prop.Str("Attachments"),
			OnChange: func([]dropzone.ItemSummary) { changes++ },
		}).Disabled(disabled)
	}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	dir := t.TempDir()
	first := writeTempFile(t, dir, "old.png", []byte("mila-dz-test"))
	fresh := writeTempFile(t, dir, "fresh.txt", []byte("hello"))

	dropPreparation(t, tt, first)
	<-p.started

	// Disable then re-enable before the old worker finishes: old batch stays canceled.
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()

	release()
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 0 || changes != 0 {
		t.Fatalf("stale batch survived disable/re-enable cycle: len=%d changes=%d", st.Len(), changes)
	}

	// A new drop after re-enable uses a fresh cancellation channel and succeeds.
	dropPreparation(t, tt, fresh)
	st.FlushAsync()
	tt.Frame()
	if items := st.Summaries(); len(items) != 1 || items[0].Name != "fresh.txt" || changes != 1 {
		t.Fatalf("fresh drop after re-enable failed: items=%+v changes=%d", items, changes)
	}
}

func TestViewReenableWithoutSecondFrameStillCancelsPriorBatch(t *testing.T) {
	p := blockPreparation(t)
	release := sync.OnceFunc(func() { close(p.release) })
	st := dropzone.NewState()
	t.Cleanup(func() {
		release()
		st.Close()
		st.FlushAsync()
	})

	disabled := ui.NewSignal(false)
	changes := 0
	uploads := 0
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{
			Label:    prop.Str("Attachments"),
			OnChange: func([]dropzone.ItemSummary) { changes++ },
			OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
				uploads++
				return nil
			},
		}).Disabled(disabled)
	}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	dir := t.TempDir()
	first := writeTempFile(t, dir, "old.png", []byte("mila-dz-test"))
	fresh := writeTempFile(t, dir, "fresh.txt", []byte("hello"))

	dropPreparation(t, tt, first)
	<-p.started

	// Paint one disabled frame, then flip back to enabled via ui.Flush without
	// drawing another frame before the old worker completes and flushes.
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	ui.Flush()

	release()
	st.FlushAsync()
	if st.Len() != 0 || changes != 0 || uploads != 0 || st.PendingAsync() || st.OwnedThumbnailCount() != 0 {
		t.Fatalf("stale batch survived painted disable + flush-only re-enable: len=%d changes=%d uploads=%d pending=%t thumbs=%d",
			st.Len(), changes, uploads, st.PendingAsync(), st.OwnedThumbnailCount())
	}

	// After settling back into enabled state, a fresh drop commits normally.
	tt.SettleFrames(2)
	dropPreparation(t, tt, fresh)
	st.FlushAsync()
	tt.Frame()
	if items := st.Summaries(); len(items) != 1 || items[0].Name != "fresh.txt" || changes != 1 || uploads != 1 {
		t.Fatalf("fresh drop after settled re-enable failed: items=%+v changes=%d uploads=%d", items, changes, uploads)
	}
}

func TestFlushAsyncAndDrainAsyncDeliverSynchronouslyForVisibleView(t *testing.T) {
	p := blockPreparation(t)
	release := sync.OnceFunc(func() { close(p.release) })
	st := dropzone.NewState()
	t.Cleanup(func() {
		release()
		st.Close()
		st.FlushAsync()
	})

	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{
			Label:    prop.Str("Attachments"),
			MaxFiles: func() int { return 20 },
		})
	}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	dir := t.TempDir()
	first := writeTempFile(t, dir, "one.png", []byte("mila-dz-test"))
	second := writeTempFile(t, dir, "two.txt", []byte("two"))

	dropPreparation(t, tt, first)
	<-p.started
	if !st.EnqueuePaths(nil, []string{second}, dropzone.BatchOptions{}) {
		t.Fatal("standalone batch refused behind view batch")
	}

	release()
	flushed := st.FlushAsync()
	drained := st.DrainAsync()
	items := st.Summaries()
	if !flushed || drained || len(items) != 2 || items[0].Name != "one.png" || items[1].Name != "two.txt" || st.PendingAsync() {
		t.Fatalf("explicit FlushAsync/DrainAsync did not deliver synchronously: flushed=%t drained=%t items=%+v pending=%t",
			flushed, drained, items, st.PendingAsync())
	}
}

func TestViewElementScrollToCancelsSynchronouslyOnFlushAsync(t *testing.T) {
	for _, input := range []string{"drop", "paste"} {
		t.Run(input, func(t *testing.T) {
			p := blockPreparation(t)
			release := sync.OnceFunc(func() { close(p.release) })
			st := dropzone.NewState()
			t.Cleanup(func() {
				release()
				st.Close()
				st.FlushAsync()
			})

			var scrollEl ui.Element
			changes := 0
			uploads := 0

			tt := testkit.New(t, func() {
				scrollEl = ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					dropzone.View(st, dropzone.Options{
						Label:    prop.Str("Attachments"),
						OnChange: func([]dropzone.ItemSummary) { changes++ },
						OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
							uploads++
							return nil
						},
					})
					ui.Box().Style(s.Height(900))
				})
			}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			dir := t.TempDir()
			blockedPath := writeTempFile(t, dir, "blocked.png", []byte("mila-dz-test"))
			freshPath := writeTempFile(t, dir, "fresh.txt", []byte("hello"))

			switch input {
			case "drop":
				dropPreparation(t, tt, blockedPath)
			case "paste":
				btn := tt.MustAccessByRole(ui.RoleButton, "Attachments")
				tt.MoveTo(btn.Bounds.Center())
				tt.Frame()
				clip, err := transfer.FileData(blockedPath)
				if err != nil {
					t.Fatal(err)
				}
				tt.SetClipboardData(clip)
				tt.Key(ui.Cmd, ui.KeyV)
			}

			<-p.started
			scrollEl.ScrollTo(0, 900)
			ui.Flush()

			release()
			if st.FlushAsync() || st.Len() != 0 || changes != 0 || uploads != 0 || st.PendingAsync() || st.OwnedThumbnailCount() != 0 {
				t.Fatalf("%s: Element.ScrollTo committed synchronously on FlushAsync: len=%d changes=%d uploads=%d pending=%t thumbs=%d",
					input, st.Len(), changes, uploads, st.PendingAsync(), st.OwnedThumbnailCount())
			}

			scrollEl.ScrollTo(0, 0)
			tt.SettleFrames(2)
			dropPreparation(t, tt, freshPath)
			// DropFiles renders a frame that can already commit an unblocked file;
			// FlushAsync finishes any still-in-flight batch synchronously.
			st.FlushAsync()
			if items := st.Summaries(); len(items) != 1 || items[0].Name != "fresh.txt" || changes != 1 || uploads != 1 || st.PendingAsync() {
				t.Fatalf("%s: fresh drop after scroll back failed: items=%+v changes=%d uploads=%d pending=%t",
					input, items, changes, uploads, st.PendingAsync())
			}
		})
	}
}

func TestViewTwoBatchesRecheckAvailabilityBetweenOnChangeCallbacks(t *testing.T) {
	for _, delivery := range []string{"flush", "auto"} {
		for _, mode := range []string{"unmount", "ancestor-disabled", "ancestor-hidden"} {
			if delivery == "flush" && mode == "ancestor-hidden" {
				// MyGo InView updates after frame layout; explicit synchronous FlushAsync
				// does not defer for ancestor Hidden(true), whereas auto post delivery does.
				continue
			}
			t.Run(delivery+"/"+mode, func(t *testing.T) {
				p := blockPreparation(t)
				release := sync.OnceFunc(func() { close(p.release) })
				p.secondStarted = make(chan struct{})
				p.secondRelease = make(chan struct{})
				releaseSecond := sync.OnceFunc(func() { close(p.secondRelease) })
				st := dropzone.NewState()
				t.Cleanup(func() {
					release()
					releaseSecond()
					st.Close()
					st.FlushAsync()
				})

				mounted := ui.NewSignal(true)
				ancestorDisabled := ui.NewSignal(false)
				ancestorHidden := ui.NewSignal(false)
				fired := false

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill)).Disabled(ancestorDisabled).Hidden(ancestorHidden).Children(func() {
						ui.Show(mounted.Get, func() {
							dropzone.View(st, dropzone.Options{
								Label:    prop.Str("Attachments"),
								MaxFiles: func() int { return 20 },
								OnChange: func(items []dropzone.ItemSummary) {
									if fired || len(items) == 0 {
										return
									}
									fired = true
									switch mode {
									case "unmount":
										mounted.Set(false)
									case "ancestor-disabled":
										ancestorDisabled.Set(true)
									case "ancestor-hidden":
										ancestorHidden.Set(true)
									}
								},
							})
						})
					})
				}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				dir := t.TempDir()
				onePath := writeTempFile(t, dir, "one.png", []byte("mila-dz-test"))
				twoPath := writeTempFile(t, dir, "two.png", []byte("mila-dz-test-second"))

				dropPreparation(t, tt, onePath)
				<-p.started
				dropPreparation(t, tt, twoPath)
				<-p.secondStarted

				release()
				releaseSecond()

				if delivery == "flush" {
					st.FlushAsync()
					tt.Frame()
				} else {
					testkit.WaitUntil(t, nil, 3*time.Second, func() bool {
						tt.Frame()
						return !st.PendingAsync() && len(st.Summaries()) > 0
					})
					tt.SettleFrames(3)
				}

				items := st.Summaries()
				if len(items) != 1 || items[0].Name != "one.png" || st.PendingAsync() {
					t.Fatalf("%s/%s committed second batch after first OnChange retired view: items=%+v pending=%t",
						delivery, mode, items, st.PendingAsync())
				}
			})
		}
	}
}

func TestViewDropAndPasteCancelBeforeLayoutAfterHideOrScroll(t *testing.T) {
	for _, input := range []string{"drop", "paste"} {
		for _, mode := range []string{"hidden", "offscreen"} {
			for _, delivery := range []string{"auto", "frame-then-flush"} {
				t.Run(input+"/"+mode+"/"+delivery, func(t *testing.T) {
					p := blockPreparation(t)
					release := sync.OnceFunc(func() { close(p.release) })
					st := dropzone.NewState()
					t.Cleanup(func() {
						release()
						st.Close()
						st.FlushAsync()
					})

					scroll := ui.NewScrollState()
					hidden := ui.NewSignal(false)
					changes := 0
					uploads := 0

					tt := testkit.New(t, func() {
						ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).TrackScroll(scroll).Children(func() {
							ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
								dropzone.View(st, dropzone.Options{
									Label:    prop.Str("Attachments"),
									OnChange: func([]dropzone.ItemSummary) { changes++ },
									OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
										uploads++
										return nil
									},
								})
							})
							ui.Box().Style(s.Height(900))
						})
					}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
					tt.SetLocale("en")
					tt.Frame()

					dir := t.TempDir()
					blockedPath := writeTempFile(t, dir, "blocked.png", []byte("mila-dz-test"))
					freshPath := writeTempFile(t, dir, "fresh.txt", []byte("hello"))

					switch input {
					case "drop":
						dropPreparation(t, tt, blockedPath)
					case "paste":
						btn := tt.MustAccessByRole(ui.RoleButton, "Attachments")
						tt.MoveTo(btn.Bounds.Center())
						tt.Frame()
						clip, err := transfer.FileData(blockedPath)
						if err != nil {
							t.Fatal(err)
						}
						tt.SetClipboardData(clip)
						tt.Key(ui.Cmd, ui.KeyV)
					}

					<-p.started

					// Mutate visibility without rendering a frame first.
					switch mode {
					case "hidden":
						hidden.Set(true)
					case "offscreen":
						scroll.ScrollTo(0, scroll.MaxY())
					}
					ui.Flush()

					release()
					if delivery == "auto" {
						// Automatic c.Post delivery waits for post-layout visibility and cancels in-frame.
						testkit.WaitUntil(t, nil, 3*time.Second, func() bool {
							tt.Frame()
							return !st.PendingAsync()
						})
					} else {
						tt.Frame()
						st.FlushAsync()
					}
					tt.Frame()

					if st.Len() != 0 || changes != 0 || uploads != 0 || st.PendingAsync() || st.OwnedThumbnailCount() != 0 {
						t.Fatalf("%s/%s/%s committed after hide/scroll: len=%d changes=%d uploads=%d pending=%t thumbs=%d",
							input, mode, delivery, st.Len(), changes, uploads, st.PendingAsync(), st.OwnedThumbnailCount())
					}

					// Restoring visibility accepts a fresh drop normally.
					switch mode {
					case "hidden":
						hidden.Set(false)
					case "offscreen":
						scroll.ScrollTo(0, 0)
					}
					tt.SettleFrames(2)
					dropPreparation(t, tt, freshPath)
					// DropFiles renders a frame that can already commit an unblocked file;
					// FlushAsync finishes any still-in-flight batch synchronously.
					st.FlushAsync()
					if items := st.Summaries(); len(items) != 1 || items[0].Name != "fresh.txt" || changes != 1 || uploads != 1 || st.PendingAsync() {
						t.Fatalf("%s/%s/%s fresh drop after restore failed: items=%+v changes=%d uploads=%d pending=%t",
							input, mode, delivery, items, changes, uploads, st.PendingAsync())
					}
					tt.Frame()
				})
			}
		}
	}
}

func TestHoverPasteShortcutReleasesWhenUnavailableMidHold(t *testing.T) {
	for _, cause := range []string{"disabled", "hidden", "offscreen"} {
		t.Run(cause, func(t *testing.T) {
			st := dropzone.NewState()
			defer st.Close()

			scroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			hostPastes := 0

			tt := testkit.New(t, func() {
				ui.Shortcut(ui.Cmd, ui.KeyV, func() { hostPastes++ })
				ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).TrackScroll(scroll).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
						dropzone.View(st, dropzone.Options{
							Label: prop.Str("Paste target"),
						}).Disabled(disabled)
					})
					ui.Box().Style(s.Height(900))
				})
			}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			btn := tt.MustAccessByRole(ui.RoleButton, "Paste target")
			tt.MoveTo(btn.Bounds.Center())
			tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, solidPNG(t, 24, previewColor)))))
			tt.KeyPress(ui.Cmd, ui.KeyV)
			st.FlushAsync()
			if hostPastes != 0 || st.Len() != 1 {
				t.Fatalf("initial hover paste failed: hostPastes=%d len=%d", hostPastes, st.Len())
			}

			// Make the dropzone unavailable while Cmd+V is still held down.
			switch cause {
			case "disabled":
				disabled.Set(true)
			case "hidden":
				hidden.Set(true)
			case "offscreen":
				scroll.ScrollTo(0, scroll.MaxY())
			}
			tt.SettleFrames(2)

			// The window-level Cmd+V shortcut must be released immediately rather than shadowed.
			tt.KeyRepeat(ui.Cmd, ui.KeyV)
			tt.KeyRelease(ui.Cmd, ui.KeyV)
			if hostPastes == 0 {
				t.Fatalf("%s: window-level Cmd+V remained shadowed while dropzone was unavailable mid-hold", cause)
			}
		})
	}
}
