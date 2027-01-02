package composer_test

import (
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func editorOnPaste(t *testing.T, ed *ui.TextAreaElement) func(string) bool {
	t.Helper()
	if ed == nil {
		t.Fatal("missing TextAreaElement")
	}
	edField := reflect.ValueOf(ed).Elem().FieldByName("ed")
	if !edField.IsValid() || edField.IsNil() {
		t.Fatal("missing internal editor")
	}
	onPasteField := edField.Elem().FieldByName("onPaste")
	if !onPasteField.IsValid() || onPasteField.IsNil() {
		t.Fatal("missing OnPaste callback")
	}
	return reflect.NewAt(onPasteField.Type(), unsafe.Pointer(onPasteField.UnsafeAddr())).Elem().Interface().(func(string) bool)
}

func setTesterClipboardReading(t *testing.T, tt *testkit.Harness, fn func()) {
	t.Helper()
	hField := reflect.ValueOf(tt.Tester).Elem().FieldByName("h")
	if !hField.IsValid() || hField.IsNil() {
		t.Fatal("missing testHost")
	}
	readingField := hField.Elem().FieldByName("clip").FieldByName("reading")
	if !readingField.IsValid() {
		t.Fatal("missing testClipboard.reading")
	}
	*(*func())(unsafe.Pointer(readingField.UnsafeAddr())) = fn
}

// middleClickPrimaryPaste reproduces MyGo's middle-button PRIMARY paste
// sequence: PointerDown(Button: 2) notifies ObserveInput first and may pump
// frames while reading PRIMARY, then pastePrimary focuses the editor, calls
// OnPaste(text), and inserts text when unhandled, followed by PointerUp(2).
func middleClickPrimaryPaste(t *testing.T, tt *testkit.Harness, ed *ui.TextAreaElement, pt ui.Point, primary string) {
	t.Helper()
	tt.PressButton(pt, 2, 1)
	if primary != "" {
		ed.Focus()
		if !editorOnPaste(t, ed)(primary) {
			lo, hi := ed.TextSelection()
			ed.ReplaceText(lo, hi, primary)
		}
	}
	tt.ReleaseButton(pt, 2)
	tt.Frame()
}

func TestEmptyTextWithPNGClipboardFallback(t *testing.T) {
	pngBytes := makeTestPNG(t, 36, 36, color.RGBA{R: 50, G: 140, B: 210, A: 255})

	t.Run("cmd_v_empty_text_plus_png", func(t *testing.T) {
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")

		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, nil),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		tt.Key(ui.Cmd, ui.KeyV)
		f.files.FlushAsync()
		tt.Frame()

		if f.files.Len() != 1 || f.state.Text != "" {
			t.Fatalf("empty text + PNG via Cmd+V: files=%d text=%q, want 1 file and empty text", f.files.Len(), f.state.Text)
		}
	})

	t.Run("command_paste_empty_text_plus_png", func(t *testing.T) {
		for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
			t.Run(cmd, func(t *testing.T) {
				f, tt := setupAttachments(t, 760, 480, nil)
				click(t, tt, "Message composer")

				tt.SetClipboardData(transfer.New(transfer.NewItem(
					transfer.Bytes(transfer.Text, []byte("")),
					transfer.Bytes(transfer.PNG, pngBytes),
				)))
				tt.Command(cmd)
				f.files.FlushAsync()
				tt.Frame()

				if f.files.Len() != 1 || f.state.Text != "" {
					t.Fatalf("empty text + PNG via Command(%s): files=%d text=%q, want 1 file and empty text", cmd, f.files.Len(), f.state.Text)
				}
			})
		}
	})

	t.Run("shift_insert_empty_text_plus_png", func(t *testing.T) {
		if ui.Cmd != ui.Ctrl {
			t.Skip("Shift+Insert paste is non-macOS only")
		}
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")

		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		tt.Key(ui.Shift, ui.KeyInsert)
		f.files.FlushAsync()
		tt.Frame()

		if f.files.Len() != 1 || f.state.Text != "" {
			t.Fatalf("empty text + PNG via Shift+Insert: files=%d text=%q, want 1 file and empty text", f.files.Len(), f.state.Text)
		}

		// Whitespace + PNG via Shift+Insert must still paste text, not PNG.
		f.files.Clear()
		tt.Frame()
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("\n")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		tt.Key(ui.Shift, ui.KeyInsert)
		f.files.FlushAsync()
		tt.Frame()
		if f.files.Len() != 0 || f.state.Text != "\n" {
			t.Fatalf("newline + PNG via Shift+Insert: files=%d text=%q, want 0 files and newline", f.files.Len(), f.state.Text)
		}
	})

	t.Run("ime_composing_cmd_v_empty_text_plus_png", func(t *testing.T) {
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")
		tt.Compose("ni", 2)

		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		tt.Key(ui.Cmd, ui.KeyV)
		f.files.FlushAsync()
		tt.Frame()

		if f.files.Len() != 1 {
			t.Fatalf("empty text + PNG via Cmd+V during IME composition: files=%d text=%q, want 1 file", f.files.Len(), f.state.Text)
		}
	})

	t.Run("context_menu_paste_empty_text_plus_png", func(t *testing.T) {
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")

		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("right click editor: %v", err)
		}
		if err := tt.ChooseMenuItem("Paste"); err != nil {
			t.Fatalf("choose Paste menu item: %v", err)
		}
		f.files.FlushAsync()
		tt.Frame()

		if f.files.Len() != 1 || f.state.Text != "" {
			t.Fatalf("empty text + PNG via context menu: files=%d text=%q, want 1 file and empty text", f.files.Len(), f.state.Text)
		}
	})

	t.Run("whitespace_text_plus_png_stays_text", func(t *testing.T) {
		cases := []struct {
			name string
			raw  string
			want string
		}{
			{name: "lf", raw: "\n", want: "\n"},
			{name: "crlf", raw: "\r\n", want: "\n"},
			{name: "space", raw: " ", want: " "},
			{name: "tab", raw: "\t", want: "\t"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				f, tt := setupAttachments(t, 760, 480, nil)
				click(t, tt, "Message composer")

				tt.SetClipboardData(transfer.New(transfer.NewItem(
					transfer.Bytes(transfer.Text, []byte(tc.raw)),
					transfer.Bytes(transfer.PNG, pngBytes),
				)))
				tt.Key(ui.Cmd, ui.KeyV)
				f.files.FlushAsync()
				tt.Frame()

				if f.files.Len() != 0 {
					t.Fatalf("whitespace %q + PNG attached %d files, want 0", tc.raw, f.files.Len())
				}
				if f.state.Text != tc.want {
					t.Fatalf("whitespace %q + PNG text = %q, want %q", tc.raw, f.state.Text, tc.want)
				}
			})
		}

		// Context menu paste must preserve the exact same strict empty-string check.
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("\n")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("right click editor: %v", err)
		}
		if err := tt.ChooseMenuItem("Paste"); err != nil {
			t.Fatalf("choose Paste menu item: %v", err)
		}
		f.files.FlushAsync()
		tt.Frame()
		if f.files.Len() != 0 || f.state.Text != "\n" {
			t.Fatalf("context menu newline + PNG: files=%d text=%q, want 0 files and newline", f.files.Len(), f.state.Text)
		}
	})

	t.Run("file_uri_priority_over_text", func(t *testing.T) {
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")

		tmpFile := filepath.Join(t.TempDir(), "spec.txt")
		if err := os.WriteFile(tmpFile, []byte("spec"), 0o600); err != nil {
			t.Fatal(err)
		}
		fileData, err := transfer.FileData(tmpFile)
		if err != nil {
			t.Fatal(err)
		}
		uriBytes, err := fileData.Read(transfer.URIList)
		if err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(transfer.New(
			transfer.NewItem(transfer.Bytes(transfer.Text, []byte(tmpFile))),
			transfer.NewItem(transfer.Bytes(transfer.URIList, uriBytes)),
		))
		tt.Key(ui.Cmd, ui.KeyV)
		f.files.FlushAsync()
		tt.Frame()

		if f.files.Len() != 1 || f.state.Text != "" {
			t.Fatalf("URI list + text: files=%d text=%q, want 1 file and empty text", f.files.Len(), f.state.Text)
		}
	})

	t.Run("empty_text_plus_unreadable_png_reports_error", func(t *testing.T) {
		f, tt := setupAttachments(t, 760, 480, nil)
		click(t, tt, "Message composer")

		pngReads := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				pngReads++
				return nil, errors.New("clipboard image unavailable")
			}),
		)))
		tt.Key(ui.Cmd, ui.KeyV)
		f.files.FlushAsync()
		tt.Frame()

		if pngReads != 1 {
			t.Fatalf("PNG lazy reads = %d, want 1", pngReads)
		}
		if f.files.Len() != 0 || f.state.Text != "" {
			t.Fatalf("unreadable PNG with empty text: files=%d text=%q", f.files.Len(), f.state.Text)
		}
		if f.files.Error() == "" {
			t.Fatal("expected localized clipboard image read error on dropzone.State")
		}
	})

	t.Run("unfocused_window_shortcut_skips_text_and_png_reads", func(t *testing.T) {
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		st := composer.NewState()
		t.Cleanup(st.Close)

		tt := testkit.NewDeferred(t, func() {
			ui.Column().Children(func() {
				ui.Button("Outside").Label("Outside")
				composer.Composer(st, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
					},
				})
			})
		}, 760, 480)
		tt.SetLocale("en")
		tt.Frame()

		click(t, tt, "Outside")
		edRect, ok := tt.Find("Message composer")
		if !ok {
			t.Fatal("composer editor not found")
		}
		tt.MoveTo(edRect.Center())
		tt.Frame()

		textReads, pngReads := 0, 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				pngReads++
				return pngBytes, nil
			}),
		)))
		setTesterClipboardReading(t, tt, func() { textReads++ })
		defer setTesterClipboardReading(t, tt, nil)

		tt.Key(ui.Cmd, ui.KeyV)
		files.FlushAsync()
		tt.Frame()

		if files.Len() != 0 || textReads != 0 || pngReads != 0 {
			t.Fatalf("unfocused window shortcut read clipboard unexpectedly: files=%d textReads=%d pngReads=%d", files.Len(), textReads, pngReads)
		}
	})
}

func TestContextMenuPasteAbortsOnDraftSwapDuringClipboardRead(t *testing.T) {
	pngBytes := makeTestPNG(t, 32, 32, color.RGBA{R: 60, G: 160, B: 120, A: 255})

	for _, tc := range []struct {
		name        string
		replacement string
		setReadOnly bool
	}{
		{name: "replace_draft_new_text", replacement: "new"},
		{name: "replace_draft_equal_empty_text", replacement: ""},
		{name: "become_readonly_during_read", setReadOnly: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			ro := ui.NewSignal(false)
			var svc *ui.Context

			tt := testkit.NewDeferred(t, func() {
				svc = ui.Current()
				composer.Composer(st, composer.Options{
					ReadOnly: ro.Get,
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
					},
				})
			}, 760, 480)
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "Message composer")

			pngReads := 0
			tt.SetClipboardData(transfer.New(transfer.NewItem(
				transfer.Bytes(transfer.Text, []byte("")),
				transfer.Lazy(transfer.PNG, func() ([]byte, error) {
					pngReads++
					return pngBytes, nil
				}),
			)))

			if err := tt.RightClick("Message composer"); err != nil {
				t.Fatalf("right click editor: %v", err)
			}

			swapped := false
			setTesterClipboardReading(t, tt, func() {
				if swapped {
					return
				}
				swapped = true
				if tc.setReadOnly {
					ro.Set(true)
					tt.Frame()
					return
				}
				svc.Post(func() { st.ReplaceDraft(tc.replacement) })
				tt.Frame()
			})
			defer setTesterClipboardReading(t, tt, nil)

			if err := tt.ChooseMenuItem("Paste"); err != nil {
				t.Fatalf("choose Paste menu item: %v", err)
			}
			files.FlushAsync()
			tt.Frame()

			if !swapped {
				t.Fatal("ReadText hook did not run during context menu Paste")
			}
			if pngReads != 0 || files.Len() != 0 {
				t.Fatalf("stale context menu Paste attached to new draft: pngReads=%d files=%d text=%q", pngReads, files.Len(), st.Text)
			}
			wantText := tc.replacement
			if tc.setReadOnly {
				wantText = ""
			}
			if st.Text != wantText {
				t.Fatalf("draft text = %q, want %q", st.Text, wantText)
			}
		})
	}
}

func TestMiddleClickPrimaryPasteIsolatesClipboard(t *testing.T) {
	pngBytes := makeTestPNG(t, 32, 32, color.RGBA{R: 200, G: 90, B: 60, A: 255})

	newHarness := func(t *testing.T) (*composer.State, *dropzone.State, *testkit.Harness, **ui.TextAreaElement) {
		t.Helper()
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		st := composer.NewState()
		t.Cleanup(st.Close)
		var ed *ui.TextAreaElement
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Children(func() {
				ui.Button("Outside").Label("Outside")
				composer.Composer(st, composer.Options{
					OnEditor: func(e *ui.TextAreaElement) { ed = e },
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
					},
				})
			})
		}, 760, 480)
		tt.SetLocale("en")
		tt.Frame()
		return st, files, tt, &ed
	}

	t.Run("primary_text_with_clipboard_png", func(t *testing.T) {
		st, files, tt, edPtr := newHarness(t)
		click(t, tt, "Message composer")

		pngReads := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				pngReads++
				return pngBytes, nil
			}),
		)))
		pt := tt.MustFind("Message composer").Center()
		middleClickPrimaryPaste(t, tt, *edPtr, pt, "selected from primary")
		files.FlushAsync()
		tt.Frame()

		if st.Text != "selected from primary" {
			t.Fatalf("draft text = %q, want %q", st.Text, "selected from primary")
		}
		if files.Len() != 0 || pngReads != 0 {
			t.Fatalf("middle-click PRIMARY paste read CLIPBOARD PNG: files=%d pngReads=%d", files.Len(), pngReads)
		}
	})

	t.Run("primary_text_with_clipboard_file_uri", func(t *testing.T) {
		st, files, tt, edPtr := newHarness(t)
		click(t, tt, "Message composer")

		tmpFile := filepath.Join(t.TempDir(), "clip.txt")
		if err := os.WriteFile(tmpFile, []byte("clip"), 0o600); err != nil {
			t.Fatal(err)
		}
		fileData, err := transfer.FileData(tmpFile)
		if err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(fileData)

		pt := tt.MustFind("Message composer").Center()
		middleClickPrimaryPaste(t, tt, *edPtr, pt, "primary note")
		files.FlushAsync()
		tt.Frame()

		if st.Text != "primary note" {
			t.Fatalf("draft text = %q, want %q", st.Text, "primary note")
		}
		if files.Len() != 0 {
			t.Fatalf("middle-click PRIMARY paste attached CLIPBOARD file: files=%d", files.Len())
		}
	})

	t.Run("primary_paste_from_unfocused_editor", func(t *testing.T) {
		st, files, tt, edPtr := newHarness(t)
		click(t, tt, "Outside")

		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
		pt := tt.MustFind("Message composer").Center()
		middleClickPrimaryPaste(t, tt, *edPtr, pt, "unfocused primary")
		files.FlushAsync()
		tt.Frame()

		if st.Text != "unfocused primary" || files.Len() != 0 || !tt.Focused("Message composer") {
			t.Fatalf("unfocused middle-click: text=%q files=%d focused=%v", st.Text, files.Len(), tt.Focused("Message composer"))
		}
	})

	t.Run("cmd_v_and_command_paste_work_right_after_middle_click", func(t *testing.T) {
		st, files, tt, edPtr := newHarness(t)
		click(t, tt, "Message composer")

		// 1. Middle-click PRIMARY paste, then immediate Cmd+V with pure PNG.
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
		pt := tt.MustFind("Message composer").Center()
		middleClickPrimaryPaste(t, tt, *edPtr, pt, "hello ")
		tt.Key(ui.Cmd, ui.KeyV)
		files.FlushAsync()
		tt.Frame()

		if st.Text != "hello " || files.Len() != 1 {
			t.Fatalf("Cmd+V after middle-click PRIMARY paste: text=%q files=%d", st.Text, files.Len())
		}

		// 2. Empty middle-click (no OnPaste fired) released outside wrap, then
		// immediate Command("paste") with empty text + PNG must still attach.
		files.Clear()
		tt.Frame()
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("")),
			transfer.Bytes(transfer.PNG, pngBytes),
		)))
		tt.PressButton(pt, 2, 1)
		tt.ReleaseButton(tt.MustFind("Outside").Center(), 2)
		tt.Frame()

		tt.Command("paste")
		files.FlushAsync()
		tt.Frame()
		if files.Len() != 1 {
			t.Fatalf("Command(paste) after empty middle-click released outside: files=%d, want 1", files.Len())
		}

		// 3. Empty middle-click while button 2 is still held, then Cmd+V with file URI.
		files.Clear()
		tt.Frame()
		tmpFile := filepath.Join(t.TempDir(), "after.txt")
		if err := os.WriteFile(tmpFile, []byte("after"), 0o600); err != nil {
			t.Fatal(err)
		}
		fileData, err := transfer.FileData(tmpFile)
		if err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(fileData)
		tt.PressButton(pt, 2, 1)
		tt.Key(ui.Cmd, ui.KeyV)
		tt.ReleaseButton(pt, 2)
		files.FlushAsync()
		tt.Frame()
		if files.Len() != 1 {
			t.Fatalf("Cmd+V while middle button held: files=%d, want 1", files.Len())
		}
	})

	t.Run("context_menu_paste_after_middle_click", func(t *testing.T) {
		st, files, tt, _ := newHarness(t)
		click(t, tt, "Message composer")

		pt := tt.MustFind("Message composer").Center()
		tt.PressButton(pt, 2, 1)
		tt.ReleaseButton(tt.MustFind("Outside").Center(), 2)
		tt.Frame()

		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("right click editor: %v", err)
		}
		if err := tt.ChooseMenuItem("Paste"); err != nil {
			t.Fatalf("choose Paste menu item: %v", err)
		}
		files.FlushAsync()
		tt.Frame()

		if files.Len() != 1 || st.Text != "" {
			t.Fatalf("context menu Paste after empty middle-click: files=%d text=%q", files.Len(), st.Text)
		}
	})

	t.Run("primary_long_text_collapses_without_reading_clipboard", func(t *testing.T) {
		st, files, tt, edPtr := newHarness(t)
		click(t, tt, "Message composer")

		pngReads := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				pngReads++
				return pngBytes, nil
			}),
		)))
		longPrimary := strings.Repeat("trace line\n", 12)
		pt := tt.MustFind("Message composer").Center()
		middleClickPrimaryPaste(t, tt, *edPtr, pt, longPrimary)
		files.FlushAsync()
		tt.Frame()

		if len(st.PastedSnippets()) != 1 || st.PastedSnippets()[0].Text != longPrimary {
			t.Fatalf("long PRIMARY paste did not collapse: snippets=%+v", st.PastedSnippets())
		}
		if st.Text != "" || files.Len() != 0 || pngReads != 0 {
			t.Fatalf("long PRIMARY paste leaked or touched CLIPBOARD: text=%q files=%d pngReads=%d", st.Text, files.Len(), pngReads)
		}
	})

	t.Run("host_decorative_overlay_isolates_primary_and_keeps_clipboard", func(t *testing.T) {
		newOverlayHarness := func(t *testing.T) (*composer.State, *dropzone.State, *testkit.Harness, **ui.TextAreaElement) {
			t.Helper()
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			var ed *ui.TextAreaElement
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(style.Size(style.Fill)).Children(func() {
					ui.Button("Outside").Label("Outside")
					composer.Composer(st, composer.Options{
						OnEditor: func(e *ui.TextAreaElement) { ed = e },
						Attachments: composer.AttachmentOptions{
							Enabled: prop.True,
							Files:   files,
						},
					})
					// Host sibling decorative layer with no event handlers and no IgnoreInput.
					ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Size(style.Fill), style.ZIndex(10))
				})
			}, 760, 480)
			tt.SetLocale("en")
			tt.Frame()
			return st, files, tt, &ed
		}

		for _, focused := range []bool{true, false} {
			name := "unfocused_png"
			if focused {
				name = "focused_png"
			}
			t.Run(name, func(t *testing.T) {
				st, files, tt, edPtr := newOverlayHarness(t)
				if focused {
					if err := tt.Focus("Message composer"); err != nil {
						t.Fatalf("focus editor: %v", err)
					}
				} else {
					if err := tt.Focus("Outside"); err != nil {
						t.Fatalf("focus outside: %v", err)
					}
				}
				tt.Frame()

				pngReads := 0
				tt.SetClipboardData(transfer.New(transfer.NewItem(
					transfer.Lazy(transfer.PNG, func() ([]byte, error) {
						pngReads++
						return pngBytes, nil
					}),
				)))
				pt := tt.MustFind("Message composer").Center()
				middleClickPrimaryPaste(t, tt, *edPtr, pt, "selected under overlay")
				files.FlushAsync()
				tt.Frame()

				if st.Text != "selected under overlay" || files.Len() != 0 || pngReads != 0 {
					t.Fatalf("overlay %s middle-click: text=%q files=%d pngReads=%d", name, st.Text, files.Len(), pngReads)
				}
			})
		}

		t.Run("focused_file_uri", func(t *testing.T) {
			st, files, tt, edPtr := newOverlayHarness(t)
			if err := tt.Focus("Message composer"); err != nil {
				t.Fatalf("focus editor: %v", err)
			}
			tt.Frame()

			tmpFile := filepath.Join(t.TempDir(), "overlay.txt")
			if err := os.WriteFile(tmpFile, []byte("overlay"), 0o600); err != nil {
				t.Fatal(err)
			}
			fileData, err := transfer.FileData(tmpFile)
			if err != nil {
				t.Fatal(err)
			}
			tt.SetClipboardData(fileData)

			pt := tt.MustFind("Message composer").Center()
			middleClickPrimaryPaste(t, tt, *edPtr, pt, "primary over file")
			files.FlushAsync()
			tt.Frame()

			if st.Text != "primary over file" || files.Len() != 0 {
				t.Fatalf("overlay file middle-click: text=%q files=%d", st.Text, files.Len())
			}
		})

		t.Run("clipboard_shortcuts_and_commands_still_work_under_overlay", func(t *testing.T) {
			st, files, tt, edPtr := newOverlayHarness(t)
			if err := tt.Focus("Message composer"); err != nil {
				t.Fatalf("focus editor: %v", err)
			}
			tt.Frame()

			pt := tt.MustFind("Message composer").Center()
			// Empty middle-click under overlay, then immediate Cmd+V with empty text + PNG.
			tt.SetClipboardData(transfer.New(transfer.NewItem(
				transfer.Bytes(transfer.Text, []byte("")),
				transfer.Bytes(transfer.PNG, pngBytes),
			)))
			tt.PressButton(pt, 2, 1)
			tt.ReleaseButton(pt, 2)
			tt.Frame()

			tt.Key(ui.Cmd, ui.KeyV)
			files.FlushAsync()
			tt.Frame()
			if files.Len() != 1 {
				t.Fatalf("Cmd+V under overlay after empty middle-click: files=%d, want 1", files.Len())
			}

			// Command("paste") and Command("pasteAndMatchStyle") under overlay.
			for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
				files.Clear()
				tt.Frame()
				tt.Command(cmd)
				files.FlushAsync()
				tt.Frame()
				if files.Len() != 1 {
					t.Fatalf("Command(%s) under overlay: files=%d, want 1", cmd, files.Len())
				}
			}

			// Shift+Insert under overlay on non-macOS.
			if ui.Cmd == ui.Ctrl {
				files.Clear()
				tt.Frame()
				tt.Key(ui.Shift, ui.KeyInsert)
				files.FlushAsync()
				tt.Frame()
				if files.Len() != 1 {
					t.Fatalf("Shift+Insert under overlay: files=%d, want 1", files.Len())
				}
			}

			// Pressing Cmd+V (held without KeyUp) with pure PNG consumed by OnTextKey
			// must not leak clipboardPaste into a subsequent middle-click PRIMARY paste.
			files.Clear()
			tt.Frame()
			tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
			tt.KeyPress(ui.Cmd, ui.KeyV)
			files.FlushAsync()
			tt.Frame()
			if files.Len() != 1 {
				t.Fatalf("held Cmd+V pure PNG: files=%d, want 1", files.Len())
			}
			middleClickPrimaryPaste(t, tt, *edPtr, pt, "after held cmd+v")
			tt.KeyRelease(ui.Cmd, ui.KeyV)
			files.FlushAsync()
			tt.Frame()
			if st.Text != "after held cmd+v" || files.Len() != 1 {
				t.Fatalf("middle-click after held Cmd+V under overlay: text=%q files=%d", st.Text, files.Len())
			}

			// Immediate paste right after ReplaceDraft without an extra frame.
			files.Clear()
			tt.Frame()
			tt.SetClipboardData(transfer.New(transfer.NewItem(
				transfer.Bytes(transfer.Text, []byte("")),
				transfer.Bytes(transfer.PNG, pngBytes),
			)))
			st.ReplaceDraft("fresh")
			tt.Key(ui.Cmd, ui.KeyV)
			files.FlushAsync()
			tt.Frame()
			if st.Text != "fresh" || files.Len() != 1 {
				t.Fatalf("immediate Cmd+V after ReplaceDraft: text=%q files=%d", st.Text, files.Len())
			}
		})

		t.Run("host_on_editor_key_intercept_does_not_leak_to_primary", func(t *testing.T) {
			type keySpec struct {
				name  string
				mods  ui.Modifiers
				key   ui.Key
				files bool
			}
			cases := []keySpec{
				{name: "cmd_v_png", mods: ui.Cmd, key: ui.KeyV},
				{name: "cmd_v_file_uri", mods: ui.Cmd, key: ui.KeyV, files: true},
			}
			if ui.Cmd == ui.Ctrl {
				cases = append(cases, keySpec{name: "shift_insert_png", mods: ui.Shift, key: ui.KeyInsert})
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					files := dropzone.NewState()
					t.Cleanup(files.Close)
					st := composer.NewState()
					t.Cleanup(st.Close)
					var ed *ui.TextAreaElement
					intercepts := 0

					tt := testkit.NewDeferred(t, func() {
						ui.Column().Style(style.Size(style.Fill)).Children(func() {
							ui.Button("Outside").Label("Outside")
							composer.Composer(st, composer.Options{
								OnEditor: func(e *ui.TextAreaElement) {
									ed = e
									e.Element.OnKey(func(k ui.KeyEvent) bool {
										if k.Key == tc.key && k.Mods == tc.mods {
											intercepts++
											return true
										}
										return false
									})
								},
								Attachments: composer.AttachmentOptions{
									Enabled: prop.True,
									Files:   files,
								},
							})
							ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Size(style.Fill), style.ZIndex(10))
						})
					}, 760, 480)
					tt.SetLocale("en")
					tt.Frame()
					if err := tt.Focus("Message composer"); err != nil {
						t.Fatalf("focus editor: %v", err)
					}
					tt.Frame()

					pngReads := 0
					if tc.files {
						tmpFile := filepath.Join(t.TempDir(), "intercept.txt")
						if err := os.WriteFile(tmpFile, []byte("intercept"), 0o600); err != nil {
							t.Fatal(err)
						}
						fileData, err := transfer.FileData(tmpFile)
						if err != nil {
							t.Fatal(err)
						}
						tt.SetClipboardData(fileData)
					} else {
						tt.SetClipboardData(transfer.New(transfer.NewItem(
							transfer.Lazy(transfer.PNG, func() ([]byte, error) {
								pngReads++
								return pngBytes, nil
							}),
						)))
					}

					tt.KeyPress(tc.mods, tc.key)
					if intercepts != 1 || pngReads != 0 || files.Len() != 0 {
						t.Fatalf("host key intercept precondition failed: intercepts=%d pngReads=%d files=%d", intercepts, pngReads, files.Len())
					}

					pt := tt.MustFind("Message composer").Center()
					middleClickPrimaryPaste(t, tt, ed, pt, "selected")
					tt.KeyRelease(tc.mods, tc.key)
					files.FlushAsync()
					tt.Frame()

					if st.Text != "selected" || files.Len() != 0 || pngReads != 0 {
						t.Fatalf("middle-click while host-intercepted key held: text=%q files=%d pngReads=%d", st.Text, files.Len(), pngReads)
					}
				})
			}
		})
	})

	t.Run("empty_middle_click_preserves_edit_burst", func(t *testing.T) {
		f := newCompletionInputTest(t)
		mountAttachmentFiles(t, f)
		f.state.ReplaceDraftWithReferences(
			"x  @alpha.go",
			[]composer.Reference{{
				ID:        "a",
				Trigger:   composer.TriggerMention,
				Category:  "file",
				Token:     "@alpha.go",
				RuneStart: 3,
				RuneEnd:   12,
			}},
		)
		f.Frame()
		f.MustFocus("Message composer")
		f.Advance(2 * time.Second)

		// Place caret right after the two spaces, before @alpha.go.
		f.Key(0, ui.KeyHome)
		f.Key(0, ui.KeyRight)
		f.Key(0, ui.KeyRight)
		f.Key(0, ui.KeyRight)
		f.Frame()

		// Start a deleting burst with Backspace (still leaves "x @alpha.go").
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if f.state.Text != "x @alpha.go" || len(f.state.References()) != 1 {
			t.Fatalf("after first backspace: text=%q refs=%+v", f.state.Text, f.state.References())
		}

		// Middle-click with no PRIMARY paste must not break the active editBurst.
		pt := f.MustFind("Message composer").Center()
		f.PressButton(pt, 2, 1)
		f.ReleaseButton(pt, 2)
		f.Frame()

		// Continue the same deleting burst so @alpha.go dissolves in one native undo step.
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if f.state.Text != "x@alpha.go" || len(f.state.References()) != 0 {
			t.Fatalf("after second backspace: text=%q refs=%+v", f.state.Text, f.state.References())
		}

		// A single Cmd+Z must restore both the pre-burst text and the tracked ref.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		if f.state.Text != "x  @alpha.go" || len(f.state.References()) != 1 || !strings.HasPrefix(f.state.References()[0].Token, "@alpha.go") {
			t.Fatalf("undo after preserved editBurst: text=%q refs=%+v", f.state.Text, f.state.References())
		}
	})
}
