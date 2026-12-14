package menu_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuSameIDClosureReplacementAndInPlaceSliceMutation(t *testing.T) {
	open := ui.NewSignal(false)
	var log []string

	subBacking := []menu.MenuGroup{{
		Items: []menu.Entry{{
			ID:    "sub-leaf",
			Label: "Sub Leaf",
		}},
	}}
	groupsBacking := []menu.MenuGroup{{
		ID:          "grp-primary",
		Label:       "Primary",
		ActionLabel: "HdrAct",
		OnAction:    func() { log = append(log, "hdr-old") },
		Items: []menu.Entry{
			{
				ID:    "leaf",
				Label: "Leaf v1",
			},
			{
				ID:       "parent",
				Label:    "Parent",
				Children: subBacking,
			},
		},
	}}
	footerBacking := []menu.MenuFooterAction{{
		ID:    "foot-act",
		Label: "Foot v1",
	}}

	groupsSig := ui.NewSignalFunc(groupsBacking, nil)
	footerSig := ui.NewSignalFunc(footerBacking, nil)

	actionSt := menu.NewActionMenuState()
	actionsBacking := []menu.ActionItem{{
		ID:       "act",
		Label:    "Run Action",
		OnInvoke: func(id string) { log = append(log, "act-old:"+id) },
	}}
	actionsSig := ui.NewSignalFunc(actionsBacking, nil)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			menu.DropdownMenu(open, groupsSig, menu.Options{
				Label:  prop.Str("Actions"),
				Footer: footerSig.Get,
				OnAction: func(id string) {
					log = append(log, "dd:"+id)
				},
			})
			row := ui.Row().Style(s.Padding(4)).Label("Action Row")
			row.Children(func() {
				menu.ActionMenu(actionSt, menu.ActionMenuOptions{
					ObjectID:     prop.Str("obj-1"),
					TriggerLabel: prop.Str("Row Actions"),
					Actions:      actionsSig.Get,
				}, row)
			})
		})
	}, testkit.WithSize(560, 420))
	tt := h.Tester

	// Open dropdown once, mutate group/entry/submenu/footer slices in place under SAME IDs.
	menuClick(t, tt, "Actions")
	groupsBacking[0].OnAction = func() { log = append(log, "hdr-new") }
	groupsBacking[0].Items[0].Label = "Leaf v2"
	subBacking[0].Items[0].Label = "Sub Leaf v2"
	footerBacking[0].Label = "Foot v2"
	groupsSig.Set(groupsBacking)
	footerSig.Set(footerBacking)
	tt.Frame()

	// Header action keeps menu open and invokes the NEW closure.
	menuClick(t, tt, "HdrAct")
	menuClick(t, tt, "Leaf v2")
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Foot v2")
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Parent")
	menuClick(t, tt, "Sub Leaf v2")

	// ActionMenu: open, replace OnInvoke closure in place under same ID, then invoke.
	menuClick(t, tt, "Row Actions")
	actionsBacking[0].OnInvoke = func(id string) { log = append(log, "act-new:"+id) }
	actionsSig.Set(actionsBacking)
	tt.Frame()
	menuClick(t, tt, "Run Action")

	want := []string{"hdr-new", "dd:leaf", "dd:foot-act", "dd:sub-leaf", "act-new:obj-1"}
	if !slices.Equal(log, want) {
		t.Fatalf("same-ID closure replacement & in-place mutation log = %v, want %v", log, want)
	}
}

func TestMenuCallerDisabledOwnershipPreserved(t *testing.T) {
	ctxOpen := ui.NewSignal(false)
	actSt := menu.NewActionMenuState()
	ctxDis := ui.NewSignal(true)
	actDis := ui.NewSignal(true)
	itemDis := ui.NewSignal(true)
	ctxClicks := 0
	actClicks := 0
	itemClicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ctxTarget := ui.Box().
				Style(s.Width(140), s.Height(36)).
				Disabled(ctxDis).
				OnClick(func() { ctxClicks++ }).
				Label("Disabled Context Host")
			menu.ContextMenu(ctxTarget, ctxOpen, []menu.MenuGroup{{
				Items: []menu.Entry{{ID: "a", Label: "Item A"}},
			}}, menu.ContextMenuOptions{Disabled: prop.False})

			actTarget := ui.Row().
				Style(s.Width(140), s.Height(36)).
				Disabled(actDis).
				OnClick(func() { actClicks++ }).
				Label("Disabled Action Host")
			actTarget.Children(func() {
				menu.ActionMenu(actSt, menu.ActionMenuOptions{
					ObjectID:    prop.Str("o1"),
					ContextOnly: true,
					Disabled:    prop.False,
					Actions:     func() []menu.ActionItem { return []menu.ActionItem{{ID: "x", Label: "Do X"}} },
				}, actTarget)
			})

			rawItem := ui.Box().
				Focusable().
				Role(ui.RoleMenuItem).
				Disabled(itemDis).
				OnClick(func() { itemClicks++ }).
				Label("Caller Disabled Item")
			menu.StyleMenuItem(rawItem)
		})
	}, testkit.WithSize(420, 320))
	tt := h.Tester

	_ = tt.Click("Disabled Context Host")
	_ = tt.RightClick("Disabled Context Host")
	_ = tt.Click("Disabled Action Host")
	_ = tt.RightClick("Disabled Action Host")
	_ = tt.Click("Caller Disabled Item")
	tt.Frame()

	if ctxOpen.Peek() || actSt.IsOpen() || actSt.IsContextOpen() {
		t.Fatalf("caller-disabled host opened menu: ctxOpen=%v actOpen=%v actCtxOpen=%v", ctxOpen.Peek(), actSt.IsOpen(), actSt.IsContextOpen())
	}
	if ctxClicks != 0 || actClicks != 0 || itemClicks != 0 {
		t.Fatalf("caller Disabled ownership clobbered: ctx=%d act=%d item=%d", ctxClicks, actClicks, itemClicks)
	}
}

func TestMenuOnDismissSynchronousReopenAndProgrammaticSilence(t *testing.T) {
	ddOpen := ui.NewSignal(false)
	ddDismisses := 0
	ddReopen := true

	ctxOpen := ui.NewSignal(false)
	ctxDismisses := 0
	ctxReopen := true

	actSt := menu.NewActionMenuState()
	actDismisses := 0
	actReopen := true

	ctxDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(16)).Children(func() {
			menu.DropdownMenu(ddOpen, []menu.MenuGroup{{
				Items: []menu.Entry{{ID: "go", Label: "Run DD"}},
			}}, menu.Options{
				Label:    prop.Str("DD"),
				OnAction: func(string) {},
				OnDismiss: func() {
					ddDismisses++
					if ddReopen {
						ddOpen.Set(true)
					}
				},
			})
			target := ui.Box().Style(s.Width(100), s.Height(36)).Label("CtxHost")
			menu.ContextMenu(target, ctxOpen, []menu.MenuGroup{{
				Items: []menu.Entry{{ID: "c", Label: "Run Ctx"}},
			}}, menu.ContextMenuOptions{
				Disabled: ctxDis.Get,
				OnAction: func(string) {},
				OnDismiss: func() {
					ctxDismisses++
					if ctxReopen {
						ctxOpen.Set(true)
					}
				},
			})
			row := ui.Row().Label("ActHost")
			row.Children(func() {
				menu.ActionMenu(actSt, menu.ActionMenuOptions{
					ObjectID:     prop.Str("1"),
					TriggerLabel: prop.Str("ActTrig"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "a", Label: "Run Act", OnInvoke: func(string) {}}}
					},
					OnDismiss: func() {
						actDismisses++
						if actReopen {
							actSt.Open.Set(true)
						}
					},
				}, row)
			})
		})
	}, testkit.WithSize(520, 320))
	tt := h.Tester

	// Dropdown: Escape fires OnDismiss, synchronous open.Set(true) keeps popup open.
	menuClick(t, tt, "DD")
	tt.Key(0, ui.KeyEscape)
	if ddDismisses != 1 || !ddOpen.Peek() || !tt.HasText("Run DD") {
		t.Fatalf("DD synchronous reopen failed: dismisses=%d open=%v hasText=%v", ddDismisses, ddOpen.Peek(), tt.HasText("Run DD"))
	}
	// Programmatic close must NOT fire OnDismiss.
	ddReopen = false
	ddOpen.Set(false)
	tt.Frame()
	if ddDismisses != 1 {
		t.Fatalf("DD programmatic close fired OnDismiss: %d", ddDismisses)
	}
	// Item activation must NOT fire OnDismiss.
	menuClick(t, tt, "DD")
	menuClick(t, tt, "Run DD")
	if ddDismisses != 1 {
		t.Fatalf("DD item activation fired OnDismiss: %d", ddDismisses)
	}

	// ContextMenu: Escape fires OnDismiss with synchronous reopen.
	if err := tt.RightClick("CtxHost"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if ctxDismisses != 1 || !ctxOpen.Peek() || !tt.HasText("Run Ctx") {
		t.Fatalf("Ctx synchronous reopen failed: dismisses=%d open=%v hasText=%v", ctxDismisses, ctxOpen.Peek(), tt.HasText("Run Ctx"))
	}
	// Unavailability retirement must NOT fire OnDismiss.
	ctxReopen = false
	ctxDis.Set(true)
	tt.Frame()
	if ctxOpen.Peek() || ctxDismisses != 1 {
		t.Fatalf("Ctx unavailability retirement misbehaved: open=%v dismisses=%d", ctxOpen.Peek(), ctxDismisses)
	}

	// ActionMenu: Escape fires OnDismiss with synchronous reopen; Close() is silent.
	menuClick(t, tt, "ActTrig")
	tt.Key(0, ui.KeyEscape)
	if actDismisses != 1 || !actSt.IsOpen() || !tt.HasText("Run Act") {
		t.Fatalf("ActionMenu synchronous reopen failed: dismisses=%d open=%v hasText=%v", actDismisses, actSt.IsOpen(), tt.HasText("Run Act"))
	}
	actReopen = false
	actSt.Close()
	tt.Frame()
	if actDismisses != 1 {
		t.Fatalf("ActionMenu programmatic Close fired OnDismiss: %d", actDismisses)
	}
}

func TestMenuDynamicThemedAndSymbolicHighlightColors(t *testing.T) {
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	darkTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	scoped := ui.NewSignal(lightTheme)
	open := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			ui.Row().Style(s.Padding(12)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{
						ID:    "accented",
						Label: "Accented",
						Highlight: &menu.MenuHighlight{
							Background: s.Palette.Accent,
							Text:       s.Palette.Text,
						},
					}},
				}}, menu.Options{Label: prop.Str("Theme Menu")})
			})
		})
	}, testkit.WithSize(400, 260))
	tt := h.Tester

	if !tt.HasText("Accented") {
		t.Fatal("menu did not start open")
	}
	imgLight := tt.Image()
	scoped.Set(darkTheme)
	tt.Frame()
	imgDark := tt.Image()
	diff := 0
	for i := 0; i < len(imgLight.Pix) && i < len(imgDark.Pix); i += 4 {
		if imgLight.Pix[i] != imgDark.Pix[i] || imgLight.Pix[i+1] != imgDark.Pix[i+1] || imgLight.Pix[i+2] != imgDark.Pix[i+2] {
			diff++
		}
	}
	if diff == 0 {
		t.Fatal("dynamic ui.Themed switch produced zero pixel changes in open menu")
	}
}

func TestMenuNilTypedNilAndConstantClosures(t *testing.T) {
	var (
		nilGroupsSig *ui.Signal[[]menu.MenuGroup]
		nilGroupsFn  func() []menu.MenuGroup
		nilBoolSig   *ui.Signal[bool]
		nilActState  *menu.ActionMenuState
	)
	open1 := ui.NewSignal(false)
	open2 := ui.NewSignal(false)
	open3 := ui.NewSignal(false)
	actSt := menu.NewActionMenuState()
	staticGroups := []menu.MenuGroup{{
		Items: []menu.Entry{{
			ID:       "x",
			Label:    "Static Item",
			Checked:  nilBoolSig,
			Selected: nilBoolSig,
		}},
	}}
	staticActions := []menu.ActionItem{{ID: "a", Label: "Static Act"}}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			// Nil & typed-nil inputs must never panic.
			menu.DropdownMenu(nil, nilGroupsSig, menu.Options{Label: prop.Str("NilOpen")})
			menu.DropdownMenu(open1, nilGroupsFn, menu.Options{Label: prop.Str("NilFn")})
			menu.ActionMenu(nilActState, menu.ActionMenuOptions{TriggerLabel: prop.Str("NilState")}, ui.Element{})
			menu.StyleMenuPanel(ui.Element{})
			menu.StyleMenuItem(ui.Element{})

			// Constant closures must never report StaticEffects.
			menu.DropdownMenu(open2, func() []menu.MenuGroup { return staticGroups }, menu.Options{
				Label:     prop.Str("ConstDD"),
				Placement: menu.MenuBelowStart,
				Width:     220,
				MaxHeight: 260,
			})
			ctxHost := ui.Box().Style(s.Width(80), s.Height(28)).Label("ConstCtx")
			menu.ContextMenu(ctxHost, open3, func() []menu.MenuGroup { return staticGroups }, menu.ContextMenuOptions{
				Disabled: prop.False,
			})
			actHost := ui.Row().Label("ConstActHost")
			actHost.Children(func() {
				menu.ActionMenu(actSt, menu.ActionMenuOptions{
					ObjectID:     prop.Str("id1"),
					Title:        prop.Str("Title"),
					Detail:       prop.Str("Detail"),
					TriggerLabel: prop.Str("ConstAct"),
					Actions:      func() []menu.ActionItem { return staticActions },
				}, actHost)
			})
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "ConstDD")
	if !tt.HasText("Static Item") {
		t.Fatal("constant-closure DropdownMenu did not render item")
	}
	tt.Key(0, ui.KeyEscape)
	menuClick(t, tt, "ConstAct")
	if !tt.HasText("Static Act") {
		t.Fatal("constant-closure ActionMenu did not render item")
	}
}

func TestMenuSubtreeRTLPropagation(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""

	h := testkit.New(t, func() {
		ui.Row().
			Direction(ui.RightToLeft).
			Style(s.Width(s.Fill), s.Padding(24)).
			Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{
						ID:    "sub",
						Label: "More",
						Children: []menu.MenuGroup{{
							Items: []menu.Entry{{
								ID:    "leaf",
								Label: "RTL Leaf",
							}},
						}},
					}},
				}}, menu.Options{
					Label:    prop.Str("RTL Menu"),
					OnAction: func(id string) { picked = id },
				})
			})
	}, testkit.WithSize(520, 320))
	tt := h.Tester

	menuClick(t, tt, "RTL Menu")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !tt.HasText("RTL Leaf") {
		t.Fatal("RTL KeyLeft did not open submenu")
	}
	tt.Key(0, ui.KeyRight)
	if tt.HasText("RTL Leaf") || !open.Peek() {
		t.Fatalf("RTL KeyRight did not close only submenu: hasLeaf=%v open=%v", tt.HasText("RTL Leaf"), open.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if picked != "leaf" {
		t.Fatalf("RTL submenu leaf picked = %q, want %q", picked, "leaf")
	}
}

func TestMenuSearchIMEAndShortcutIsolation(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{
				Items: []menu.Entry{{
					ID:                "filter",
					Label:             "Filter",
					SearchPlaceholder: "Search...",
					Children: []menu.MenuGroup{{
						Items: []menu.Entry{
							{ID: "a", Label: "alpha/one"},
							{ID: "b", Label: "beta"},
						},
					}},
				}},
			}}, menu.Options{Label: prop.Str("SearchMenu")})
		})
	}, testkit.WithSize(480, 340))
	tt := h.Tester

	menuClick(t, tt, "SearchMenu")
	menuClick(t, tt, "Filter")
	tt.Key(0, ui.KeySlash)
	tt.Type("alpha/one")
	if !tt.HasText("alpha/one") || tt.HasText("beta") {
		t.Fatalf("slash inside search input was swallowed or did not filter: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("beta") || !open.Peek() {
		t.Fatalf("first Escape should clear search query while keeping submenu open: open=%v texts=%v", open.Peek(), tt.Texts())
	}

	// An empty query gives Escape to the submenu's focus handler after preedit.
	tt.Compose("ni", 2)
	client := tt.TextInputState().Client
	if client == nil || !tt.Focused("Search...") {
		t.Fatal("submenu search lost text input focus")
	}
	if _, marked := client.MarkedRange(); !marked {
		t.Fatal("submenu search did not receive preedit")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() || !tt.Focused("Search...") || !tt.HasText("beta") {
		t.Fatal("Escape during preedit moved focus out of the empty submenu search")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || !menuAccess(t, tt, ui.RoleMenu, "Filter").Focused {
		t.Fatal("Escape after preedit cancellation did not return focus to the submenu")
	}
}

func TestMenuReduceMotionOffscreenAndWindowIdleZeroFrames(t *testing.T) {
	open := ui.NewSignal(false)
	sw := ui.NewSignal(false)
	actSt := menu.NewActionMenuState()
	reduce := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{
						ID:      "sw",
						Label:   "Toggle Switch",
						Control: menu.MenuControlSwitch,
						Checked: sw,
					}},
				}}, menu.Options{
					Label: prop.Str("HoverDD"),
					Hover: true,
				})
				row := ui.Row().Label("HoldRow")
				row.Children(func() {
					menu.ActionMenu(actSt, menu.ActionMenuOptions{
						ObjectID:     prop.Str("h1"),
						TriggerLabel: prop.Str("HoldMenu"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{
								ID:           "del",
								Label:        "Hold Delete",
								HoldDuration: time.Second,
								OnInvoke:     func(string) {},
							}}
						},
					}, row)
				})
			})
		})
	}, testkit.WithSize(480, 320))
	tt := h.Tester

	menuClick(t, tt, "HoverDD")
	menuClick(t, tt, "Toggle Switch")
	tt.Advance(50 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("inline switch under ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	tt.Key(0, ui.KeyEscape)

	menuClick(t, tt, "HoldMenu")
	tt.Key(0, ui.KeyDown)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(200 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Advance(50 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("hold retract under ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	tt.SetWindowHidden(true)
	tt.Advance(50 * time.Millisecond)
	if actSt.IsOpen() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("WindowHidden left open popup or idle work: open=%v frameReq=%v timers=%d", actSt.IsOpen(), tt.FrameRequested(), tt.Timers())
	}
}

func TestHoldActionCompetingPointerPressCancelsPrimaryAndSpaceHolds(t *testing.T) {
	st := menu.NewActionMenuState()
	invokes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.ActionMenu(st, menu.ActionMenuOptions{
				ObjectID:     prop.Str("obj-hold"),
				Title:        prop.Str("Hold Header"),
				TriggerLabel: prop.Str("HoldActions"),
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{
						{
							ID:           "purge",
							Label:        "Purge Item",
							Danger:       true,
							HoldDuration: 400 * time.Millisecond,
							OnInvoke:     func(string) { invokes++ },
						},
						{
							ID:       "sibling",
							Label:    "Sibling Action",
							OnInvoke: func(string) {},
						},
					}
				},
			}, ui.Element{})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	// 1) Primary pointer hold interrupted by middle-button press on a sibling item (stealing capture)
	// and on the header (keeping Purge Item focused).
	menuClick(t, tt, "HoldActions")
	purgeBox := menuAccess(t, tt, ui.RoleMenuItem, "Purge Item").Bounds
	sibBox := menuAccess(t, tt, ui.RoleMenuItem, "Sibling Action").Bounds
	hdrBox, ok := tt.Find("Hold Header")
	if !ok {
		t.Fatal("hold menu header not found")
	}
	purgePt := ui.Point{X: purgeBox.X + purgeBox.W/2, Y: purgeBox.Y + purgeBox.H/2}
	sibPt := ui.Point{X: sibBox.X + sibBox.W/2, Y: sibBox.Y + sibBox.H/2}
	hdrPt := ui.Point{X: hdrBox.X + hdrBox.W/2, Y: hdrBox.Y + hdrBox.H/2}

	tt.MoveTo(purgePt)
	tt.PressButton(purgePt, 0, 1)
	tt.Advance(150 * time.Millisecond)
	// Middle-button press (button=2) on sibling steals pointer capture without opening a context menu.
	tt.PressButton(sibPt, 2, 1)
	tt.ReleaseButton(purgePt, 0)
	tt.ReleaseButton(sibPt, 2)
	tt.Advance(450 * time.Millisecond)

	if tt.Timers() != 0 {
		t.Fatalf("competing sibling pointer press during primary hold left %d active timers", tt.Timers())
	}
	if st.ArmedID() != "" || st.DispatchedID() != "" || invokes != 0 {
		t.Fatalf("competing sibling pointer press failed to cancel primary hold: armed=%q disp=%q invokes=%d", st.ArmedID(), st.DispatchedID(), invokes)
	}

	// Also verify competing middle-button press on non-focusing header while item stays focused.
	tt.MoveTo(purgePt)
	tt.PressButton(purgePt, 0, 1)
	tt.Advance(150 * time.Millisecond)
	tt.PressButton(hdrPt, 2, 1)
	tt.ReleaseButton(purgePt, 0)
	tt.ReleaseButton(hdrPt, 2)
	tt.Advance(450 * time.Millisecond)
	if tt.Timers() != 0 || st.ArmedID() != "" || st.DispatchedID() != "" || invokes != 0 {
		t.Fatalf("competing header pointer press failed to cancel primary hold: timers=%d armed=%q disp=%q invokes=%d", tt.Timers(), st.ArmedID(), st.DispatchedID(), invokes)
	}

	// Subsequent full Enter hold on the same item must still confirm cleanly.
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeyEnter)
	tt.Advance(450 * time.Millisecond)
	tt.KeyRelease(0, ui.KeyEnter)
	if invokes != 1 {
		t.Fatalf("subsequent Enter hold after canceled pointer hold invokes = %d, want 1", invokes)
	}

	// 2) Space hold interrupted by middle-button press on sibling while Purge Item stays focused.
	menuClick(t, tt, "HoldActions")
	tt.Key(0, ui.KeyHome)
	hdrBox, ok = tt.Find("Hold Header")
	if !ok {
		t.Fatal("hold menu header not found on reopen")
	}
	hdrPt = ui.Point{X: hdrBox.X + hdrBox.W/2, Y: hdrBox.Y + hdrBox.H/2}

	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(150 * time.Millisecond)
	tt.PressButton(hdrPt, 2, 1)
	tt.ReleaseButton(hdrPt, 2)
	tt.Advance(450 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)

	if tt.Timers() != 0 {
		t.Fatalf("competing pointer press during Space hold left %d active timers", tt.Timers())
	}
	if st.ArmedID() != "" || st.DispatchedID() != "" || invokes != 1 {
		t.Fatalf("competing pointer press failed to cancel Space hold: armed=%q disp=%q invokes=%d", st.ArmedID(), st.DispatchedID(), invokes)
	}

	// Subsequent full Space hold must rearm and confirm cleanly.
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(450 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if invokes != 2 {
		t.Fatalf("subsequent Space hold after canceled Space hold invokes = %d, want 2", invokes)
	}
}

func TestContextAndActionMenuTargetRebindIsolationHostPreservationDirectionAndDisabled(t *testing.T) {
	t.Run("ContextMenu", func(t *testing.T) {
		open := ui.NewSignal(false)
		hostOpenA := ui.NewSignal(false)
		hostOpenB := ui.NewSignal(false)
		disA := ui.NewSignal(true)
		clicksA, clicksB := 0, 0
		var elA, elB ui.Element
		targetSig := ui.NewSignal(ui.Element{}).OwnedWrite()

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				elA = ui.Box().
					Style(s.Width(160), s.Height(36)).
					Direction(ui.LeftToRight).
					Disabled(disA).
					TabStop(true).
					Label("HostA").
					OnClick(func() { clicksA++ })
				hostMenuA := ui.ContextMenuBase(elA, hostOpenA)
				hostMenuA.Popup(func(panel ui.Element) {
					ui.Text("NativeHostMenuA")
				})

				elB = ui.Box().
					Style(s.Width(160), s.Height(36)).
					Direction(ui.RightToLeft).
					TabStop(true).
					Label("HostB").
					OnClick(func() { clicksB++ })
				hostMenuB := ui.ContextMenuBase(elB, hostOpenB)
				hostMenuB.Popup(func(panel ui.Element) {
					ui.Text("NativeHostMenuB")
				})

				targetSig.Set(elA)
				ui.DynamicOn(targetSig.Get, func(tg ui.Element) {
					menu.ContextMenu(tg, open, []menu.MenuGroup{{
						ID:          "g",
						Label:       "GroupStart",
						ActionLabel: "GroupEnd",
						OnAction:    func() {},
						Items:       []menu.Entry{{ID: "act", Label: "SharedAction"}},
					}}, menu.ContextMenuOptions{
						Label:    prop.Str("SharedCtx"),
						OnAction: func(string) {},
					})
				})
			})
		}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
		tt := h.Tester
		h.SettleFrames(2)

		ptA := ui.Point{X: elA.Bounds().X + elA.Bounds().W/2, Y: elA.Bounds().Y + elA.Bounds().H/2}
		ptB := ui.Point{X: elB.Bounds().X + elB.Bounds().W/2, Y: elB.Bounds().Y + elB.Bounds().H/2}

		// A starts disabled: right-clicking A must not open.
		tt.RightClickAt(ptA)
		if open.Peek() {
			t.Fatal("disabled target A opened context menu")
		}

		// Rebind A (disabled, LTR) -> B (enabled, RTL): B must open immediately in RTL without inheriting A's disabled state.
		targetSig.Set(elB)
		tt.Frame()
		tt.RightClickAt(ptB)
		if !open.Peek() || !tt.HasText("SharedAction") {
			t.Fatal("enabled target B did not open immediately after rebinding from disabled target A")
		}
		panelRect := menuAccess(t, tt, ui.RoleMenu, "SharedCtx").Bounds
		endRect := menuAccess(t, tt, ui.RoleMenuItem, "GroupEnd").Bounds
		if endRect.X+endRect.W/2 >= panelRect.X+panelRect.W/2 {
			t.Fatalf("expected RTL header action on left side of panel for target B, got panel=%+v end=%+v", panelRect, endRect)
		}
		tt.Key(0, ui.KeyEscape)

		// Enable retired A while B is bound: right-clicking A must NOT open B/shared menu and MUST preserve A's own host menu + OnClick.
		disA.Set(false)
		h.SettleFrames(2)
		tt.ClickAt(ptA)
		if clicksA != 1 {
			t.Fatalf("retired A host OnClick = %d, want 1", clicksA)
		}
		tt.RightClickAt(ptA)
		if open.Peek() || tt.HasText("SharedAction") {
			t.Fatal("retired target A opened shared context menu while bound to B")
		}
		if !hostOpenA.Peek() || !tt.HasText("NativeHostMenuA") {
			t.Fatal("retired target A lost its own native host context menu")
		}
		tt.Key(0, ui.KeyEscape)

		// Remove target (nil/zero): B must no longer open shared menu and must retain its own host menu + OnClick.
		targetSig.Set(ui.Element{})
		tt.Frame()
		tt.ClickAt(ptB)
		if clicksB != 1 {
			t.Fatalf("unbound B host OnClick = %d, want 1", clicksB)
		}
		tt.RightClickAt(ptB)
		if open.Peek() || tt.HasText("SharedAction") {
			t.Fatal("unbound target B opened shared context menu")
		}
		if !hostOpenB.Peek() || !tt.HasText("NativeHostMenuB") {
			t.Fatal("unbound target B lost its own native host context menu")
		}
		tt.Key(0, ui.KeyEscape)

		// Reattach to enabled LTR target A: opens shared menu in LTR direction.
		targetSig.Set(elA)
		tt.Frame()
		tt.RightClickAt(ptA)
		if !open.Peek() || !tt.HasText("SharedAction") {
			t.Fatal("reattached target A did not open shared context menu")
		}
		panelRect = menuAccess(t, tt, ui.RoleMenu, "SharedCtx").Bounds
		endRect = menuAccess(t, tt, ui.RoleMenuItem, "GroupEnd").Bounds
		if endRect.X+endRect.W/2 <= panelRect.X+panelRect.W/2 {
			t.Fatalf("expected LTR header action on right side of panel for reattached target A, got panel=%+v end=%+v", panelRect, endRect)
		}
		tt.Key(0, ui.KeyEscape)
	})

	t.Run("ActionMenu", func(t *testing.T) {
		st := menu.NewActionMenuState()
		hostOpenA := ui.NewSignal(false)
		hostOpenB := ui.NewSignal(false)
		disA := ui.NewSignal(true)
		clicksA, clicksB := 0, 0
		var elA, elB ui.Element
		targetSig := ui.NewSignal(ui.Element{}).OwnedWrite()

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				elA = ui.Row().
					Style(s.Width(180), s.Height(36)).
					Direction(ui.LeftToRight).
					Disabled(disA).
					TabStop(true).
					Label("ActHostA").
					OnClick(func() { clicksA++ })
				hostMenuA := ui.ContextMenuBase(elA, hostOpenA)
				hostMenuA.Popup(func(panel ui.Element) {
					ui.Text("NativeActHostA")
				})

				elB = ui.Row().
					Style(s.Width(180), s.Height(36)).
					Direction(ui.RightToLeft).
					TabStop(true).
					Label("ActHostB").
					OnClick(func() { clicksB++ })
				hostMenuB := ui.ContextMenuBase(elB, hostOpenB)
				hostMenuB.Popup(func(panel ui.Element) {
					ui.Text("NativeActHostB")
				})

				targetSig.Set(elA)
				ui.DynamicOn(targetSig.Get, func(tg ui.Element) {
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID:     prop.Str("o-rebind"),
						TriggerLabel: prop.Str("ActTrig"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{
								ID:       "run",
								Command:  "CMD",
								Label:    "RunItem",
								OnInvoke: func(string) {},
							}}
						},
					}, tg)
				})
			})
		}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
		tt := h.Tester
		h.SettleFrames(2)

		ptA := ui.Point{X: elA.Bounds().X + elA.Bounds().W/2, Y: elA.Bounds().Y + elA.Bounds().H/2}
		ptB := ui.Point{X: elB.Bounds().X + elB.Bounds().W/2, Y: elB.Bounds().Y + elB.Bounds().H/2}

		// Disabled A must not open.
		tt.RightClickAt(ptA)
		if st.IsContextOpen() {
			t.Fatal("disabled ActionMenu target A opened")
		}

		// Rebind disabled LTR A -> enabled RTL B: must open immediately in RTL.
		targetSig.Set(elB)
		tt.Frame()
		tt.RightClickAt(ptB)
		if !st.IsContextOpen() || !tt.HasText("RunItem") {
			t.Fatal("ActionMenu target B failed to open immediately after rebinding from disabled target A")
		}
		cmdRect, ok1 := tt.Find("CMD")
		rowRect := menuAccess(t, tt, ui.RoleMenuItem, "RunItem").Bounds
		if !ok1 || cmdRect.X+cmdRect.W/2 <= rowRect.X+rowRect.W/2 {
			t.Fatalf("expected RTL ActionMenu command on right side of row for target B, got cmd=%+v row=%+v", cmdRect, rowRect)
		}
		tt.Key(0, ui.KeyEscape)

		// Enable retired A while B is bound: right-clicking A must NOT open B's session and must preserve A's own host menu + OnClick.
		disA.Set(false)
		h.SettleFrames(2)
		tt.ClickAt(ptA)
		if clicksA != 1 {
			t.Fatalf("retired ActionMenu target A OnClick = %d, want 1", clicksA)
		}
		tt.RightClickAt(ptA)
		if st.IsContextOpen() || tt.HasText("RunItem") {
			t.Fatal("retired ActionMenu target A opened B's context session")
		}
		if !hostOpenA.Peek() || !tt.HasText("NativeActHostA") {
			t.Fatal("retired ActionMenu target A lost its own native host context menu")
		}
		tt.Key(0, ui.KeyEscape)

		// Remove target (nil/zero) then reattach LTR A.
		targetSig.Set(ui.Element{})
		tt.Frame()
		tt.ClickAt(ptB)
		if clicksB != 1 {
			t.Fatalf("unbound ActionMenu target B OnClick = %d, want 1", clicksB)
		}
		tt.RightClickAt(ptB)
		if st.IsContextOpen() || !hostOpenB.Peek() {
			t.Fatalf("unbound ActionMenu target B wrong menu state: ctx=%v hostB=%v", st.IsContextOpen(), hostOpenB.Peek())
		}
		tt.Key(0, ui.KeyEscape)

		targetSig.Set(elA)
		tt.Frame()
		tt.RightClickAt(ptA)
		if !st.IsContextOpen() || !tt.HasText("RunItem") {
			t.Fatal("reattached ActionMenu target A failed to open")
		}
		cmdRect, ok1 = tt.Find("CMD")
		rowRect = menuAccess(t, tt, ui.RoleMenuItem, "RunItem").Bounds
		if !ok1 || cmdRect.X+cmdRect.W/2 >= rowRect.X+rowRect.W/2 {
			t.Fatalf("expected LTR ActionMenu command on left side of row for reattached target A, got cmd=%+v row=%+v", cmdRect, rowRect)
		}
		tt.Key(0, ui.KeyEscape)
	})
}

func TestMenusBlockZeroFrameAncestorDisableBeforeDispatch(t *testing.T) {
	t.Run("DropdownMenu/LeafCheckHeaderFooter", func(t *testing.T) {
		for _, target := range []string{"leaf", "check", "header", "footer"} {
			t.Run(target, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				open := ui.NewSignal(false)
				chk := ui.NewSignal(false)
				actions := 0
				headerCalls := 0
				dismisses := 0

				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Disabled(ancDis).Children(func() {
						menu.DropdownMenu(open, []menu.MenuGroup{{
							ID:          "g",
							Label:       "Group",
							ActionLabel: "ResetGroup",
							OnAction:    func() { headerCalls++ },
							Items: []menu.Entry{
								{ID: "leaf", Label: "LeafItem"},
								{ID: "chk", Label: "CheckItem", Checked: chk, KeepOpen: true, Control: menu.MenuControlCheckbox},
							},
						}}, menu.Options{
							Label:     prop.Str("ZeroFrameDD"),
							Width:     240,
							Footer:    func() []menu.MenuFooterAction { return []menu.MenuFooterAction{{ID: "foot", Label: "FooterCmd"}} },
							OnAction:  func(string) { actions++ },
							OnDismiss: func() { dismisses++ },
						})
					})
				}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
				tt := h.Tester

				menuClick(t, tt, "ZeroFrameDD")
				var bounds ui.Rect
				switch target {
				case "leaf":
					bounds = menuAccess(t, tt, ui.RoleMenuItem, "LeafItem").Bounds
				case "check":
					bounds = menuAccess(t, tt, ui.RoleMenuItemCheckBox, "CheckItem").Bounds
				case "header":
					bounds = menuAccess(t, tt, ui.RoleMenuItem, "ResetGroup").Bounds
				case "footer":
					bounds = menuAccess(t, tt, ui.RoleMenuItem, "FooterCmd").Bounds
				}
				pt := ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}
				tt.Press(pt, 0)
				// Disable ancestor with ZERO intermediate Frame calls before release.
				ancDis.Set(true)
				tt.Release(pt)

				if actions != 0 || headerCalls != 0 || chk.Peek() || dismisses != 0 {
					t.Fatalf("zero-frame ancestor disable bypassed on %s: actions=%d header=%d chk=%v dismisses=%d", target, actions, headerCalls, chk.Peek(), dismisses)
				}
			})
		}
	})

	t.Run("ContextMenu/LeafAndCheck", func(t *testing.T) {
		for _, target := range []string{"leaf", "check"} {
			t.Run(target, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				open := ui.NewSignal(false)
				chk := ui.NewSignal(false)
				actions := 0
				dismisses := 0

				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Disabled(ancDis).Children(func() {
						box := ui.Box().Style(s.Width(160), s.Height(40)).TabStop(true).Label("CtxAnchor")
						menu.ContextMenu(box, open, []menu.MenuGroup{{
							ID: "g",
							Items: []menu.Entry{
								{ID: "leaf", Label: "CtxLeaf"},
								{ID: "chk", Label: "CtxCheck", Checked: chk, KeepOpen: true, Control: menu.MenuControlCheckbox},
							},
						}}, menu.ContextMenuOptions{
							Label:     prop.Str("ZeroFrameCtx"),
							OnAction:  func(string) { actions++ },
							OnDismiss: func() { dismisses++ },
						})
					})
				}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
				tt := h.Tester

				if err := tt.RightClick("CtxAnchor"); err != nil {
					t.Fatal(err)
				}
				var bounds ui.Rect
				if target == "leaf" {
					bounds = menuAccess(t, tt, ui.RoleMenuItem, "CtxLeaf").Bounds
				} else {
					bounds = menuAccess(t, tt, ui.RoleMenuItemCheckBox, "CtxCheck").Bounds
				}
				pt := ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}
				tt.Press(pt, 0)
				ancDis.Set(true)
				tt.Release(pt)

				if actions != 0 || chk.Peek() || dismisses != 0 {
					t.Fatalf("zero-frame ancestor disable bypassed on context %s: actions=%d chk=%v dismisses=%d", target, actions, chk.Peek(), dismisses)
				}
			})
		}
	})

	t.Run("ActionMenu/ClickConfirmHold", func(t *testing.T) {
		for _, target := range []string{"click", "confirm", "hold"} {
			t.Run(target, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				st := menu.NewActionMenuState()
				invokes := 0

				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Disabled(ancDis).Children(func() {
						menu.ActionMenu(st, menu.ActionMenuOptions{
							ObjectID:     prop.Str("obj-zf"),
							TriggerLabel: prop.Str("ZeroFrameAct"),
							CancelLabel:  prop.Str("Cancel"),
							Actions: func() []menu.ActionItem {
								return []menu.ActionItem{
									{ID: "run", Label: "QuickRun", OnInvoke: func(string) { invokes++ }},
									{ID: "del", Label: "ConfirmDel", ConfirmLabel: "ReallyDel", OnInvoke: func(string) { invokes++ }},
									{ID: "hold", Label: "HoldPurge", HoldDuration: 300 * time.Millisecond, OnInvoke: func(string) { invokes++ }},
								}
							},
						}, ui.Element{})
					})
				}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
				tt := h.Tester

				menuClick(t, tt, "ZeroFrameAct")
				switch target {
				case "click":
					r := menuAccess(t, tt, ui.RoleMenuItem, "QuickRun").Bounds
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					tt.Press(pt, 0)
					ancDis.Set(true)
					tt.Release(pt)
				case "confirm":
					r := menuAccess(t, tt, ui.RoleMenuItem, "ConfirmDel").Bounds
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					tt.Press(pt, 0)
					ancDis.Set(true)
					tt.Release(pt)
				case "hold":
					r := menuAccess(t, tt, ui.RoleMenuItem, "HoldPurge").Bounds
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					tt.MoveTo(pt)
					tt.Press(pt, 0)
					ancDis.Set(true)
					tt.Advance(350 * time.Millisecond)
					tt.Release(pt)
				}

				if invokes != 0 || st.ArmedID() != "" || st.DispatchedID() != "" {
					t.Fatalf("zero-frame ancestor disable bypassed on action %s: invokes=%d armed=%q disp=%q", target, invokes, st.ArmedID(), st.DispatchedID())
				}
			})
		}
	})
}

func TestStyleMenuItemSafeOnLeafAndInvalidElements(t *testing.T) {
	clicks := 0
	showDead := ui.NewSignal(true)
	var deadEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			row := ui.Row().
				Style(s.Width(200), s.Height(36), s.Align(s.Center), s.Gap(8)).
				Label("MenuHostRow").
				OnClick(func() { clicks++ })
			row.Children(func() {
				boxEl := ui.Box().Style(s.Width(20), s.Height(20))
				menu.StyleMenuItem(boxEl)

				txtEl := ui.Text("PlainText")
				menu.StyleMenuItem(txtEl)
			})

			linkEl := ui.Link("StandaloneLink", "https://example.com")
			menu.StyleMenuItem(linkEl)

			ui.Show(showDead, func() {
				deadEl = ui.Box().Style(s.Width(16), s.Height(16))
			})
			menu.StyleMenuItem(ui.Element{})
		})
	}, testkit.WithSize(360, 200))
	tt := h.Tester

	if err := tt.Click("MenuHostRow"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("host row clicks = %d, want 1", clicks)
	}

	showDead.Set(false)
	tt.Frame()
	menu.StyleMenuItem(deadEl)
}

func TestSubmenuParentReorderRoutesToOriginalBranch(t *testing.T) {
	for _, backingMode := range []string{"shared-backing", "independent-backing"} {
		t.Run(backingMode, func(t *testing.T) {
			open := ui.NewSignal(false)
			chkA := ui.NewSignal(false)
			chkX := ui.NewSignal(false)
			deepChkA := ui.NewSignal(false)
			deepChkX := ui.NewSignal(false)
			headerA, headerX := 0, 0
			var actions []string

			makeSubTree := func(prefix string, leafSig, deepSig *ui.Signal[bool], onHeader func()) []menu.MenuGroup {
				return []menu.MenuGroup{{
					ID:          "sub",
					Label:       "SubGroup",
					ActionLabel: "SubHeader",
					OnAction:    onHeader,
					Items: []menu.Entry{
						{ID: "leaf", Label: prefix + "Leaf", Checked: leafSig, KeepOpen: true, Control: menu.MenuControlCheckbox},
						{
							ID:    "nested",
							Label: "Nested",
							Children: []menu.MenuGroup{{
								ID: "deep-g",
								Items: []menu.Entry{
									{ID: "deep-leaf", Label: "TargetZone", Checked: deepSig, KeepOpen: true, Control: menu.MenuControlCheckbox},
								},
							}},
						},
					},
				}}
			}

			origChildrenA := makeSubTree("A-", chkA, deepChkA, func() { headerA++ })
			entryA := menu.Entry{
				ID:                "branch-a",
				Label:             "Branch A",
				SearchPlaceholder: "Filter...",
				Children:          origChildrenA,
			}
			entryX := menu.Entry{
				ID:                "branch-x",
				Label:             "Branch X",
				SearchPlaceholder: "Filter...",
				Children:          makeSubTree("X-", chkX, deepChkX, func() { headerX++ }),
			}

			groupsSig := ui.NewSignalFunc([]menu.MenuGroup{{
				ID:    "root",
				Items: []menu.Entry{entryA},
			}}, nil)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(open, groupsSig, menu.Options{
						Label:    prop.Str("ProjectedRoot"),
						Width:    240,
						OnAction: func(id string) { actions = append(actions, id) },
					})
				})
			}, testkit.WithSize(720, 460), testkit.WithReduceMotion(true))
			tt := h.Tester

			// Open Branch A submenu at initial index (0, 0), then move the pointer
			// into Branch A's submenu so inserting X at row 0 does not place X under
			// the hovering pointer and auto-open X's submenu.
			menuClick(t, tt, "ProjectedRoot")
			rowA := menuAccess(t, tt, ui.RoleMenuItem, "Branch A").Bounds
			tt.MoveTo(ui.Point{X: rowA.X + rowA.W/2, Y: rowA.Y + rowA.H/2})
			tt.Advance(250 * time.Millisecond)
			leafA := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "A-Leaf").Bounds
			tt.MoveTo(ui.Point{X: leafA.X + leafA.W/2, Y: leafA.Y + leafA.H/2})

			// Insert sibling X BEFORE A so A shifts from index 0 to index 1.
			nextA := entryA
			if backingMode == "independent-backing" {
				nextA.Children = makeSubTree("A-", chkA, deepChkA, func() { headerA++ })
			}
			groupsSig.Set([]menu.MenuGroup{{
				ID:    "root",
				Items: []menu.Entry{entryX, nextA},
			}})
			tt.Frame()
			rowX := menuAccess(t, tt, ui.RoleMenuItem, "Branch X").Bounds
			rowA = menuAccess(t, tt, ui.RoleMenuItem, "Branch A").Bounds
			if rowX.Y >= rowA.Y {
				t.Fatal("Branch X was not inserted before Branch A")
			}

			// 1) Activate direct leaf in Branch A: must toggle ONLY chkA, never chkX.
			menuClick(t, tt, "A-Leaf")
			if !chkA.Peek() || chkX.Peek() {
				t.Fatalf("direct leaf routed to wrong branch: chkA=%v chkX=%v", chkA.Peek(), chkX.Peek())
			}

			// 2) Activate group header action in Branch A: must invoke ONLY headerA, never headerX.
			menuClick(t, tt, "SubHeader")
			if headerA != 1 || headerX != 0 {
				t.Fatalf("group header routed to wrong branch: headerA=%d headerX=%d", headerA, headerX)
			}

			// 3) Search inside Branch A to promote grandchild "TargetZone": must toggle ONLY deepChkA, never deepChkX.
			tt.Key(0, ui.KeySlash)
			tt.Type("TargetZone")
			menuClick(t, tt, "TargetZone")
			if !deepChkA.Peek() || deepChkX.Peek() {
				t.Fatalf("promoted search leaf routed to wrong branch: deepChkA=%v deepChkX=%v", deepChkA.Peek(), deepChkX.Peek())
			}
			if !slices.Equal(actions, []string{"leaf", "deep-leaf"}) {
				t.Fatalf("actions after reorder = %v, want [leaf deep-leaf]", actions)
			}

			// The menu bar forwards writable checkboxes. A disabled intermediate
			// row must prevent both the write and the callback at release.
			target := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "TargetZone").Bounds
			pt := ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2}
			tt.Press(pt, 0)
			nextA.Children[0].Items[1].Disabled = true
			tt.Release(pt)
			if !deepChkA.Peek() || deepChkX.Peek() || len(actions) != 2 {
				t.Fatalf("disabled branch changed promoted leaf: A=%v X=%v actions=%v", deepChkA.Peek(), deepChkX.Peek(), actions)
			}
		})
	}
}

func TestSubmenuSearchDoesNotStealOtherEditorShortcutsAndGuardsIME(t *testing.T) {
	t.Run("SecondEditorPreservesSlashAndCtrlF", func(t *testing.T) {
		open := ui.NewSignal(false)
		otherVal := ui.NewSignal("")
		otherCtrlF := 0
		var otherIn *ui.TextInputElement

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{
						ID:                "filter",
						Label:             "FilterSub",
						SearchPlaceholder: "Filter items",
						Children: []menu.MenuGroup{{
							Items: []menu.Entry{
								{ID: "a", Label: "Alpha"},
								{ID: "b", Label: "Beta"},
							},
						}},
					}},
				}}, menu.Options{Label: prop.Str("SearchHost")})

				otherIn = ui.TextInputBase(otherVal)
				otherIn.Label("OtherEditor").Style(s.Width(200), s.Height(32))
				otherIn.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == ui.Ctrl && k.Key == ui.KeyF {
						otherCtrlF++
						return true
					}
					return false
				})
			})
		}, testkit.WithSize(540, 360), testkit.WithReduceMotion(true))
		tt := h.Tester

		menuClick(t, tt, "SearchHost")
		menuClick(t, tt, "FilterSub")
		if !tt.HasText("Alpha") || !tt.HasText("Beta") {
			t.Fatal("searchable submenu did not open")
		}

		// Move focus to the second editor while the non-modal submenu remains open.
		otherIn.Focus()
		tt.Frame()
		if !otherIn.Focused() {
			t.Fatal("second editor did not receive focus")
		}

		tt.Key(0, ui.KeySlash)
		tt.Type("/")
		tt.Key(ui.Ctrl, ui.KeyF)

		if !otherIn.Focused() {
			t.Fatal("submenu search stole focus from second editor on '/' or Ctrl+F")
		}
		if otherVal.Peek() != "/" {
			t.Fatalf("second editor text = %q, want \"/\"", otherVal.Peek())
		}
		if otherCtrlF != 1 {
			t.Fatalf("second editor Ctrl+F count = %d, want 1", otherCtrlF)
		}
		if !tt.HasText("Alpha") || !tt.HasText("Beta") {
			t.Fatal("submenu search consumed second editor input")
		}
	})

	t.Run("DirectInputHubIMEPreeditGuardReceivesEscape", func(t *testing.T) {
		val := ui.NewSignal("")
		var in *ui.TextInputElement
		escCalls, escPresses := 0, 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
					escPresses++
				}
			}).Children(func() {
				in = input.SearchInput(val, input.SearchOptions{
					Label:   prop.Str("IMEField"),
					OnClear: func() { escCalls++ },
				})
			})
		}, testkit.WithSize(320, 140))
		tt := h.Tester

		in.Focus()
		tt.Frame()
		// A non-empty query arms the same Escape shortcut used in submenu search.
		tt.Type("a")
		tt.Compose("ni", 2)
		if !in.Composing() {
			t.Fatal("search editor did not mark active composition")
		}
		// KeyPress delivers the key even when the input method would filter Key.
		tt.KeyPress(0, ui.KeyEscape)
		tt.KeyRelease(0, ui.KeyEscape)
		if escPresses != 1 || val.Peek() != "a" {
			t.Fatalf("preedit Escape presses=%d query=%q, want 1 and %q", escPresses, val.Peek(), "a")
		}
		if escCalls != 0 {
			t.Fatalf("Escape shortcut fired during active IME preedit (calls=%d)", escCalls)
		}

		// Commit composition text and verify Escape shortcut fires normally afterward.
		tt.Type("你")
		if in.Composing() || val.Peek() != "a你" {
			t.Fatalf("after commit composing=%v query=%q, want false and %q", in.Composing(), val.Peek(), "a你")
		}
		tt.Key(0, ui.KeyEscape)
		if escPresses != 2 || val.Peek() != "" {
			t.Fatalf("after Escape presses=%d query=%q, want 2 and an empty query", escPresses, val.Peek())
		}
		if escCalls != 1 {
			t.Fatalf("Escape shortcut after composition commit calls = %d, want 1", escCalls)
		}
	})
}

func TestMenuHighlightAccentTextUpdateRefreshesRowPixels(t *testing.T) {
	t1 := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	t1.AccentText = s.RGB(20, 90, 230)
	t2 := t1
	t2.AccentText = s.RGB(220, 40, 20)

	scoped := ui.NewSignal(&t1)
	open := ui.NewSignal(false)
	sel := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{
						ID:       "hi",
						Label:    "HighlightedRow",
						Selected: sel,
						Highlight: &menu.MenuHighlight{
							Background: s.Palette.AccentText,
							Text:       s.Palette.Background,
						},
					}},
				}}, menu.Options{
					Label:    prop.Str("HighlightMenu"),
					Width:    220,
					OnAction: func(string) {},
				})
			})
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "HighlightMenu")
	tt.Key(0, ui.KeyHome)
	rowNode := menuAccess(t, tt, ui.RoleMenuItemRadio, "HighlightedRow")
	if rowNode.Disabled {
		t.Fatal("highlighted row should be enabled")
	}
	r := rowNode.Bounds
	samplePt := ui.Point{X: r.X + r.W - 10, Y: r.Y + r.H/2}

	before := tt.Image().RGBAAt(int(samplePt.X), int(samplePt.Y))

	// Mutate ONLY AccentText while keeping mode, contrast, and all other native palette colors identical.
	scoped.Set(&t2)
	h.SettleFrames(2)

	after := tt.Image().RGBAAt(int(samplePt.X), int(samplePt.Y))
	if before == after {
		t.Fatalf("MenuHighlight row pixel stayed stale after AccentText-only theme update: %v", after)
	}
}

func TestDropdownMenuFooterWithoutOnActionDisabledAndDoesNotClose(t *testing.T) {
	open := ui.NewSignal(false)
	chk := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{
				Items: []menu.Entry{{
					ID:       "toggle",
					Label:    "ToggleMe",
					Checked:  chk,
					KeepOpen: true,
				}},
			}}, menu.Options{
				Label: prop.Str("FooterMenu"),
				Width: 240,
				Footer: func() []menu.MenuFooterAction {
					return []menu.MenuFooterAction{
						{ID: "manage", Label: "ManageFooter"},
					}
				},
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "FooterMenu")
	footNode := menuAccess(t, tt, ui.RoleMenuItem, "ManageFooter")
	if !footNode.Disabled {
		t.Fatal("footer item without OnAction must expose disabled accessibility state")
	}

	// Keyboard navigation must skip the disabled footer item.
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	if tt.Focused("ManageFooter") {
		t.Fatal("keyboard navigation focused disabled footer item")
	}

	// Clicking the disabled footer item must not close the menu.
	r := footNode.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !open.Peek() || !tt.HasText("ManageFooter") {
		t.Fatalf("clicking footer item without OnAction closed menu: open=%v", open.Peek())
	}
}

func TestDropdownAndActionMenuDynamicBindingSwapViaDynamicOn(t *testing.T) {
	openA := ui.NewSignal(false)
	openB := ui.NewSignal(false)
	openSig := ui.NewSignal(openA)

	stA := menu.NewActionMenuState()
	stB := menu.NewActionMenuState()
	stSig := ui.NewSignal(stA)

	var ddTrig, actTrig ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.DynamicOn(openSig.Get, func(op *ui.Signal[bool]) {
				ddTrig = menu.DropdownMenu(op, []menu.MenuGroup{{
					Items: []menu.Entry{{ID: "a", Label: "Alpha"}},
				}}, menu.Options{
					Label:    prop.Str("StableDD"),
					OnAction: func(string) {},
				})
				if ddTrig.Valid() {
					ddTrig.Style(s.Width(177))
				}
			})

			ui.DynamicOn(stSig.Get, func(st *menu.ActionMenuState) {
				actTrig = menu.ActionMenu(st, menu.ActionMenuOptions{
					ObjectID:     prop.Str("stable-obj"),
					TriggerLabel: prop.Str("StableAct"),
					Actions:      func() []menu.ActionItem { return []menu.ActionItem{{ID: "x", Label: "DoX", OnInvoke: func(string) {}}} },
				}, ui.Element{})
				if actTrig.Valid() {
					actTrig.Style(s.Width(144))
				}
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	tt := h.Tester

	if !ddTrig.Valid() || !actTrig.Valid() {
		t.Fatalf("initial triggers invalid: dd=%v act=%v", ddTrig.Valid(), actTrig.Valid())
	}

	// Swap DropdownMenu open signal A -> B via DynamicOn: retires A and binds B.
	openA.Set(true)
	tt.Frame()
	openSig.Set(openB)
	tt.Frame()
	if openA.Peek() || !ddTrig.Valid() {
		t.Fatalf("DropdownMenu swap failed: openA=%v valid=%v", openA.Peek(), ddTrig.Valid())
	}
	if w := ddTrig.Bounds().W; w < 176.5 || w > 177.5 {
		t.Fatalf("DropdownMenu caller width lost across A->B swap: got %.1f want 177", w)
	}
	// Swap B -> nil -> A: removes layout slot while nil, then restores cleanly.
	openSig.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "StableDD"); ok {
		t.Fatal("unbound DropdownMenu remained accessible")
	}
	openSig.Set(openA)
	tt.Frame()
	if !ddTrig.Valid() {
		t.Fatal("DropdownMenu trigger invalid after nil->A restore")
	}
	if w := ddTrig.Bounds().W; w < 176.5 || w > 177.5 {
		t.Fatalf("DropdownMenu caller width lost after nil->A restore: got %.1f want 177", w)
	}

	// Swap ActionMenu state A -> B via DynamicOn: retires A and binds B.
	stA.Open.Set(true)
	tt.Frame()
	stSig.Set(stB)
	tt.Frame()
	if stA.IsOpen() || !actTrig.Valid() {
		t.Fatalf("ActionMenu swap failed: stAOpen=%v valid=%v", stA.IsOpen(), actTrig.Valid())
	}
	if w := actTrig.Bounds().W; w < 143.5 || w > 144.5 {
		t.Fatalf("ActionMenu caller width lost across A->B swap: got %.1f want 144", w)
	}
	stSig.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "StableAct"); ok {
		t.Fatal("unbound ActionMenu remained accessible")
	}
	stSig.Set(stA)
	tt.Frame()
	if !actTrig.Valid() {
		t.Fatal("ActionMenu trigger invalid after nil->A restore")
	}
	if w := actTrig.Bounds().W; w < 143.5 || w > 144.5 {
		t.Fatalf("ActionMenu caller width lost after nil->A restore: got %.1f want 144", w)
	}
}

func TestSubmenuRemovingSearchPlaceholderClearsQueryImmediately(t *testing.T) {
	open := ui.NewSignal(false)
	placeholder := ui.NewSignal("Filter items")

	groupsFn := func() []menu.MenuGroup {
		return []menu.MenuGroup{{
			ID: "root",
			Items: []menu.Entry{{
				ID:                "sub",
				Label:             "SearchableSub",
				SearchPlaceholder: placeholder.Get(),
				Children: []menu.MenuGroup{{
					ID: "items",
					Items: []menu.Entry{
						{ID: "alpha", Label: "AlphaItem"},
						{ID: "beta", Label: "BetaItem"},
					},
				}},
			}},
		}}
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groupsFn, menu.Options{
				Label:    prop.Str("ClearSearchDD"),
				Width:    240,
				OnAction: func(string) {},
			})
		})
	}, testkit.WithSize(560, 360), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "ClearSearchDD")
	menuClick(t, tt, "SearchableSub")
	tt.Type("Beta")
	if tt.HasText("AlphaItem") || !tt.HasText("BetaItem") {
		t.Fatalf("search did not filter AlphaItem out: texts=%v", tt.Texts())
	}

	// Clear SearchPlaceholder while submenu remains open: all items must restore in the same frame.
	placeholder.Set("")
	tt.Frame()
	if !tt.HasText("AlphaItem") || !tt.HasText("BetaItem") {
		t.Fatalf("removing SearchPlaceholder did not immediately restore unfiltered items: texts=%v", tt.Texts())
	}

	// Re-enabling SearchPlaceholder must start with an empty query (both items visible).
	placeholder.Set("Filter again")
	tt.Frame()
	if !tt.HasText("AlphaItem") || !tt.HasText("BetaItem") {
		t.Fatalf("re-enabling SearchPlaceholder retained stale query: texts=%v", tt.Texts())
	}
}

func TestMenuTopLevelClosureCaptureVsLiveGroupAndItemReplacement(t *testing.T) {
	open := ui.NewSignal(false)
	topActionV1, topActionV2 := 0, 0
	topDismissV1, topDismissV2 := 0, 0
	groupV1, groupV2 := 0, 0

	// Caller-owned indirection allows dynamic top-level callback replacement even
	// though Options.OnAction and Options.OnDismiss are captured by value at mount.
	activeTopAction := func(string) { topActionV1++ }
	activeTopDismiss := func() { topDismissV1++ }

	groupsSig := ui.NewSignalFunc([]menu.MenuGroup{{
		ID:          "g",
		Label:       "Group",
		ActionLabel: "HeaderRun",
		OnAction:    func() { groupV1++ },
		Items:       []menu.Entry{{ID: "leaf", Label: "LeafRun"}},
	}}, nil)

	opts := menu.Options{
		Label:     prop.Str("BoundaryDD"),
		Width:     240,
		OnAction:  func(id string) { activeTopAction(id) },
		OnDismiss: func() { activeTopDismiss() },
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groupsSig, opts)
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Mutating local opts fields after mount has no effect because opts was passed by value;
	// swapping caller-owned forwarding closures and live MenuGroup.OnAction both take effect.
	opts.OnAction = func(string) { t.Error("mutating caller Options copy after mount should not affect mounted menu") }
	opts.OnDismiss = func() { t.Error("mutating caller Options copy after mount should not affect mounted menu") }

	activeTopAction = func(string) { topActionV2++ }
	activeTopDismiss = func() { topDismissV2++ }
	groupsSig.Set([]menu.MenuGroup{{
		ID:          "g",
		Label:       "Group",
		ActionLabel: "HeaderRun",
		OnAction:    func() { groupV2++ },
		Items:       []menu.Entry{{ID: "leaf", Label: "LeafRun"}},
	}})
	tt.Frame()

	menuClick(t, tt, "BoundaryDD")
	menuClick(t, tt, "HeaderRun")
	menuClick(t, tt, "LeafRun")
	menuClick(t, tt, "BoundaryDD")
	tt.Key(0, ui.KeyEscape)

	if topActionV1 != 0 || topActionV2 != 1 {
		t.Fatalf("top-level OnAction counts = v1:%d v2:%d, want 0/1", topActionV1, topActionV2)
	}
	if topDismissV1 != 0 || topDismissV2 != 1 {
		t.Fatalf("top-level OnDismiss counts = v1:%d v2:%d, want 0/1", topDismissV1, topDismissV2)
	}
	if groupV1 != 0 || groupV2 != 1 {
		t.Fatalf("live group header OnAction counts = v1:%d v2:%d, want 0/1", groupV1, groupV2)
	}
}

func TestMenuDisabledContract(t *testing.T) {
	t.Run("DropdownMenu", func(t *testing.T) {
		var open *ui.Signal[bool]
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				fires = 0
				return menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{ID: "run", Label: "Run"}},
				}}, menu.Options{
					Label:    prop.Str("ContractDD"),
					OnAction: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if err := h.Click("ContractDD"); err != nil {
					return
				}
				if open.Peek() {
					_ = h.Click("Run")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ActionMenu", func(t *testing.T) {
		var st *menu.ActionMenuState
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = menu.NewActionMenuState()
				fires = 0
				return menu.ActionMenu(st, menu.ActionMenuOptions{
					ObjectID:     prop.Str("obj"),
					TriggerLabel: prop.Str("ContractAct"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{
							ID:       "run",
							Label:    "RunAct",
							OnInvoke: func(string) { fires++ },
						}}
					},
				}, ui.Element{})
			},
			Trigger: func(h *testkit.Harness) {
				if err := h.Click("ContractAct"); err != nil {
					return
				}
				if st.IsOpen() {
					_ = h.Click("RunAct")
				}
			},
			Fires: func() int { return fires },
		})
	})
}
