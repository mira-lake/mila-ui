package gallery

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallSecretRequest(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale string
		width  int
	}{{"zh-Hans", 780}, {"en", 360}} {
		t.Run(tc.locale, func(t *testing.T) {
			var demo toolCallDemo
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				palette := theme.Theme(tc.width > 360)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background)).Children(func() { demo.render() })
			}, float32(tc.width), 1300)
			tt.SetLocale(tc.locale)
			tr := func(k string) string { return galleryText(tc.locale, k) }
			click := func(k string) { t.Helper(); mustClick(t, tt, tr(k)) }
			focusSeed := func() {
				t.Helper()
				field, ok := tt.AccessByRole(ui.RoleTextField, tr("callSecretField"))
				if !ok {
					t.Fatal("missing private editor")
				}
				tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
			}
			grantEnabled := func(want bool) {
				t.Helper()
				b, ok := tt.AccessByRole(ui.RoleButton, tr("callSecretGrant"))
				if !ok || b.Disabled == want {
					t.Fatal("unexpected signing action availability")
				}
			}
			click("callFamilySemantic")
			m := inventoryMaterials["callHeadSecret"]
			history := tr("callHeadSecretName") + " " + m.headerSummary(tc.locale) + " " + tr(inventoryStatus(m))
			pending := tr("callHeadSecretName") + " inventory.json · Ed25519 " + tr("callNeedsInput")
			start := func() { t.Helper(); mustClick(t, tt, history); click("callSecretRequest") }
			start()
			grantEnabled(false)
			focusSeed()
			tt.Type("invalid")
			grantEnabled(true)
			click("callSecretGrant")
			if !tt.HasText(tr("callSecretSeedError")) || demo.secretRequest.attempts[0].signature != nil {
				t.Fatal("invalid input produced a signature")
			}
			mustClick(t, tt, pending)
			mustClick(t, tt, pending)
			grantEnabled(false)
			focusSeed()
			tt.Type("discard on navigation")
			click("callFamilyNative")
			click("callFamilySemantic")
			grantEnabled(false)
			seed := bytes.Repeat([]byte{0x67}, ed25519.SeedSize)
			encoded := base64.StdEncoding.EncodeToString(seed)
			focusSeed()
			tt.Type(encoded)
			field, ok := tt.AccessByRole(ui.RoleTextField, tr("callSecretField"))
			if !ok || !field.Password || field.Value != "" || tt.HasText(encoded) {
				t.Fatal("masked draft exposed its value")
			}
			tt.SetClipboard("unchanged")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() == encoded {
				t.Fatal("password copied to clipboard")
			}
			shot(t, tt, "secret-input-"+tc.locale)
			click("callSecretGrant")
			first := demo.secretRequest.attempts[0]
			verify := func(r *signingRequest) ed25519.PublicKey {
				t.Helper()
				if r.phase != "approved" || r.signature == nil {
					t.Fatal("missing execution receipt")
				}
				sum := sha256.Sum256(inventoryJSON)
				pub, e := base64.StdEncoding.DecodeString(r.signature.PublicKey)
				sig, err := base64.StdEncoding.DecodeString(r.signature.Signature)
				if e != nil || err != nil || r.signature.SHA256 != hex.EncodeToString(sum[:]) || !ed25519.Verify(pub, inventoryJSON, sig) || ed25519.Verify(pub, []byte("other file"), sig) {
					t.Fatal("invalid inventory signature")
				}
				return pub
			}
			if !bytes.Equal(verify(first), ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)) {
				t.Fatal("supplied seed was not used")
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tr("callSecretField")); ok || tt.HasText(encoded) {
				t.Fatal("submitted draft remained visible")
			}
			executionHeader := tr("callSecretSign") + " inventory.json " + tr("callDone")
			mustClick(t, tt, executionHeader)
			output, ok := tt.AccessByRole(ui.RoleTextField, tr("callFeedbackBlock"))
			if !ok || !strings.Contains(output.Value, first.signature.PublicKey) || strings.Contains(output.Value, encoded) {
				t.Fatal("public execution receipt missing or disclosed a private value")
			}
			mustClick(t, tt, executionHeader)
			start()
			click("callSecretGenerate")
			grantEnabled(true)
			click("callSecretGrant")
			if bytes.Equal(verify(demo.secretRequest.attempts[1]), verify(first)) {
				t.Fatal("one-time key reused the previous key")
			}
			start()
			focusSeed()
			tt.Type(encoded)
			click("callSecretDeny")
			last := demo.secretRequest.attempts[2]
			if last.phase != "denied" || last.signature != nil || !tt.HasText(history) || !tt.HasText(tr("callSecretDeclined")) {
				t.Fatal("decline changed history or executed the operation")
			}
		})
	}
}

func TestToolCallSecretGroupCollapseClearsDraft(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var demo toolCallDemo
			tt := newGalleryTester(t, demo.render, 780, 1300)
			tt.SetLocale(locale)
			tr := func(k string) string { return galleryText(locale, k) }
			mustClick(t, tt, tr("callFamilySemantic"))
			m := inventoryMaterials["callHeadSecret"]
			mustClick(t, tt, tr("callHeadSecretName")+" "+m.headerSummary(locale)+" "+tr(inventoryStatus(m)))
			mustClick(t, tt, tr("callSecretRequest"))
			request := demo.secretRequest.attempts[0]
			enter := func(value byte) []byte {
				t.Helper()
				field, ok := tt.AccessByRole(ui.RoleTextField, tr("callSecretField"))
				if !ok || !field.Password {
					t.Fatal("missing private editor")
				}
				tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
				seed := bytes.Repeat([]byte{value}, ed25519.SeedSize)
				tt.Type(base64.StdEncoding.EncodeToString(seed))
				if grant, ok := tt.AccessByRole(ui.RoleButton, tr("callSecretGrant")); !ok || grant.Disabled {
					t.Fatal("entering a seed did not enable signing")
				}
				return seed
			}
			enter(0x67)
			group := tr("callSectionDecisions") + " " + galleryText(locale, "callIndexCount", map[string]any{"count": 2})
			mustClick(t, tt, group)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tr("callSecretField")); ok {
				t.Fatal("collapsed decisions group still exposes the seed field")
			}
			mustClick(t, tt, group)
			if len(demo.secretRequest.attempts) != 1 || request.phase != "pending" || !request.open.Peek() {
				t.Fatal("collapsing the decisions group changed the request")
			}
			if grant, ok := tt.AccessByRole(ui.RoleButton, tr("callSecretGrant")); !ok || !grant.Disabled {
				t.Fatal("reopening the group allowed signing with the previous seed")
			}
			seed := enter(0x42)
			mustClick(t, tt, tr("callSecretGrant"))
			want := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
			if request.signature == nil || request.signature.PublicKey != base64.StdEncoding.EncodeToString(want) {
				t.Fatal("reopened request did not use the new seed")
			}
		})
	}
}
