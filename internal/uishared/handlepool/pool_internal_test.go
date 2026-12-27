package handlepool

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

type ptrRowKey struct {
	id string
}

func TestSlotsClearsFocusKeyAfterDeliveryAndUnmount(t *testing.T) {
	ui.TakeTurn(t)
	var slots Slots[*ptrRowKey]
	rowA := &ptrRowKey{id: "a"}
	rowB := &ptrRowKey{id: "b"}
	rows := ui.NewSignalFunc([]*ptrRowKey{rowA}, nil)

	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Button("FocusA").OnClick(func() {
				slots.RequestFocus(rowA)
			})
			ui.Button("AddAndFocusB").OnClick(func() {
				rows.Set([]*ptrRowKey{rowA, rowB})
				slots.RequestFocus(rowB)
			})
			ui.For(rows, func(k *ptrRowKey) *ptrRowKey { return k }, func(k *ptrRowKey) {
				slots.Bind(k, ui.Button(k.id).Key(k.id))
			})
		})
	}, 240, 160)
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("owned writes: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("static effects: %v", got)
		}
		if got := tt.StoreWrites(); len(got) > 0 {
			t.Errorf("store writes: %v", got)
		}
		tt.Close()
	})

	// 1. Delivered RequestFocus on an already-mounted key clears focusKey and target flag.
	if err := tt.Click("FocusA"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("a") {
		t.Fatal("rowA did not receive focus")
	}
	if slots.hasFocusTarget || slots.focusKey != nil || slots.pendingFocus {
		t.Fatalf("delivered focus retained key state: hasTarget=%v key=%v pending=%v",
			slots.hasFocusTarget, slots.focusKey, slots.pendingFocus)
	}

	// 2. Pending RequestFocus delivered via Bind also clears focusKey and target flag.
	if err := tt.Click("AddAndFocusB"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("b") {
		t.Fatal("rowB did not receive focus")
	}
	if slots.hasFocusTarget || slots.focusKey != nil || slots.pendingFocus {
		t.Fatalf("deferred Bind focus retained key state: hasTarget=%v key=%v pending=%v",
			slots.hasFocusTarget, slots.focusKey, slots.pendingFocus)
	}

	// 3. Requesting focus for rowC (not yet mounted) while unmounting rowA preserves rowC.
	rowC := &ptrRowKey{id: "c"}
	slots.RequestFocus(rowC)
	rows.Set([]*ptrRowKey{rowB})
	tt.Frame()
	if !slots.hasFocusTarget || !slots.pendingFocus || slots.focusKey != rowC {
		t.Fatalf("unmounting unrelated row cleared newer pending focus: hasTarget=%v pending=%v key=%v",
			slots.hasFocusTarget, slots.pendingFocus, slots.focusKey)
	}

	// Mount rowC and verify focus delivers and clears target state.
	rows.Set([]*ptrRowKey{rowB, rowC})
	tt.Frame()
	if !tt.Focused("c") {
		t.Fatal("rowC did not receive preserved pending focus")
	}
	if slots.hasFocusTarget || slots.focusKey != nil || slots.pendingFocus {
		t.Fatalf("delivered rowC focus retained key state: hasTarget=%v key=%v pending=%v",
			slots.hasFocusTarget, slots.focusKey, slots.pendingFocus)
	}

	// 4. Unmounting all rows leaves zero entries and zero retained focus keys.
	rows.Set(nil)
	tt.Frame()
	if len(slots.entries) != 0 || slots.hasFocusTarget || slots.focusKey != nil || slots.held.current != nil || slots.held.target != (ui.Element{}) {
		t.Fatalf("unmounted slots retained state: len=%d hasTarget=%v key=%v hasBinding=%v heldTarget=%v",
			len(slots.entries), slots.hasFocusTarget, slots.focusKey, slots.held.current != nil, slots.held.target)
	}
}
