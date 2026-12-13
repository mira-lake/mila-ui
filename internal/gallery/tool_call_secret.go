package gallery

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

// Only public outcomes belong in the conversation. The original recorded
// decline has no known target. Starting a signing request is a separate action.
type secretRequestReplay struct {
	open     *ui.Signal[bool]
	attempts []*signingRequest
}

type signingRequest struct {
	phase     string
	open      *ui.Signal[bool]
	signature *inventorySignature
	execution sessionRowState
}

// The editor owns the draft only while the pending detail is mounted.
type signingDraft struct {
	seed     string
	generate bool
}

type inventorySignature struct {
	File      string `json:"file"`
	SHA256    string `json:"sha256"`
	PublicKey string `json:"ed25519PublicKey"`
	Signature string `json:"signature"`
	formatted string
}

// This local operation can only sign the embedded inventory. The automatic
// path creates its private key here and never returns it to the editor.
func signInventory(d *signingDraft) (*inventorySignature, string) {
	var key ed25519.PrivateKey
	if d.generate {
		var err error
		_, key, err = ed25519.GenerateKey(nil)
		if err != nil {
			return nil, "callSecretGenerateError"
		}
	} else {
		seed, err := base64.StdEncoding.Strict().DecodeString(d.seed)
		defer clear(seed)
		if err != nil || len(seed) != ed25519.SeedSize {
			return nil, "callSecretSeedError"
		}
		key = ed25519.NewKeyFromSeed(seed)
	}
	defer clear(key)
	signature := ed25519.Sign(key, inventoryJSON)
	sum := sha256.Sum256(inventoryJSON)
	sig := &inventorySignature{
		File: "inventory.json", SHA256: hex.EncodeToString(sum[:]),
		PublicKey: base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)),
		Signature: base64.StdEncoding.EncodeToString(signature),
	}
	body, _ := json.MarshalIndent(sig, "", "  ")
	sig.formatted = string(body)
	return sig, ""
}

func (r *secretRequestReplay) render(width float32, m inventoryMaterial, prefs *toolCallIconSettings, group *card.ToolGroupState) {
	c := ui.Current()
	text := func(k string) string { return galleryText(c.Locale(), k) }
	o := card.ToolCallOptions{StyleFunc: prefs.readCardStyle, Name: text("callHeadSecretName"), NameWidth: width, Icon: icons.KeyRound(), IconColorFunc: prefs.iconColor("interaction"), BusyIconAccentFunc: prefs.readBusyAccent, Summary: m.headerSummary(c.Locale()), Status: text(inventoryStatus(m))}
	applyToolCallOutcome(&o, m.Status)
	attempts := ui.NewSignal(len(r.attempts))
	pending := ui.NewSignal(len(r.attempts) > 0 && r.attempts[len(r.attempts)-1].phase == "pending")
	o.Detail = func() {
		secretRequestTimes(m)
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.44))).AccessHidden(true)
		toolCallFooter(func() {
			button.Button(text("callSecretRequest"), button.Options{Icon: icons.KeyRound, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Disabled(pending.Get).
				OnClick(func() {
					if len(r.attempts) == 0 || r.attempts[len(r.attempts)-1].phase != "pending" {
						r.open.Set(false)
						r.attempts = append(r.attempts, &signingRequest{phase: "pending", open: ui.NewSignal(true)})
						pending.Set(true)
						attempts.Set(len(r.attempts))
					}
				})
		})
	}
	card.ToolCall(toolOpen(&r.open), o)
	ui.For(func() []int { return rowIndices(attempts.Get()) }, intKey, func(i int) { r.attempts[i].render(width, prefs, pending, group) })
}

func (r *signingRequest) render(width float32, prefs *toolCallIconSettings, pending *ui.Signal[bool], group *card.ToolGroupState) {
	phase := ui.NewSignal(r.phase)
	c := ui.Current()
	text := func(k string) string { return galleryText(c.Locale(), k) }
	o := toolReceipt(func() card.ToolCallOptions {
		_ = phase.Get()
		status := "callNeedsInput"
		if r.phase == "approved" {
			status = "callSecretGranted"
		} else if r.phase == "denied" {
			status = "callDenied"
		}
		o := card.ToolCallOptions{StyleFunc: prefs.readCardStyle, Name: text("callHeadSecretName"), NameWidth: width, Icon: icons.KeyRound(), IconColorFunc: prefs.iconColor("interaction"), BusyIconAccentFunc: prefs.readBusyAccent, Summary: "inventory.json · Ed25519", Status: text(status)}
		applyToolCallOutcome(&o, r.phase)
		return o
	})
	o.Detail = func() {
		ui.DynamicOn(phase.Get, func(p string) {
			switch p {
			case "pending":
				// The group keeps folded rows mounted. The private draft belongs
				// only to the visible request, even when the row stays open.
				visible := func() bool { return r.open.Get() && (group == nil || group.IsOpen()) }
				ui.Show(visible, func() {
					r.editor(func(result *inventorySignature) {
						if !ui.Untrack(visible) || r.phase != "pending" {
							return
						}
						r.phase = "denied"
						if result != nil {
							r.phase = "approved"
							r.signature = result
						}
						pending.Set(false)
						phase.Set(r.phase)
					})
				})
			case "approved":
				ui.Text(text("callSecretUsed")).Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			case "denied":
				ui.Text(text("callSecretDeclined")).Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
		})
	}
	card.ToolCall(toolOpen(&r.open), o)
	ui.Show(textEquals(phase, "approved"), func() {
		card.ToolCall(toolOpen(&r.execution.open), card.ToolCallOptions{
			StyleFunc: prefs.readCardStyle,
			Name:      text("callSecretSign"), NameWidth: width, Summary: r.signature.File, Icon: icons.FileCheck(), IconColorFunc: prefs.iconColor("command"), Succeeded: true, Status: text("callDone"),
			Detail: func() {
				r.execution.feedback("signature", "json", r.signature.formatted)
			},
		})
	})
}

func (r *signingRequest) editor(finish func(*inventorySignature)) {
	c := ui.Current()
	text := func(k string) string { return galleryText(c.Locale(), k) }
	form := ui.Column().Key("signing-request").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(9))
	seed := ui.NewSignal("")
	generate := ui.NewSignal(false)
	problem := ui.NewSignal("")
	ui.OnCleanup(setText(seed, ""))
	form.Children(func() {
		ui.Text(text("callSecretPurpose")).Style(s.Width(s.Fill), s.FontSize(14), s.FontWeight(550), s.LineHeight(1.45))
		ui.Text(text("callSecretScope")).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(text("callSecretField")).Style(s.Grow(1), s.FontSize(13))
			button.Button(func() string {
				if generate.Get() {
					return text("callSecretManual")
				}
				return text("callSecretGenerate")
			}, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { seed.Set(""); problem.Set(""); generate.Set(!generate.Peek()) })
		})
		ui.Show(generate, func() {
			ui.Text(text("callSecretEphemeral")).Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}, func() {
			input.PasswordInput(seed, input.Options{
				Label:       func() string { return text("callSecretField") },
				Placeholder: func() string { return text("callSecretFormat") },
				Icon:        icons.LockKeyhole,
				Size:        button.Small,
				Invalid:     textDiffers(problem, ""),
			}).OnChange(setText(problem, ""))
		})
		ui.Show(textDiffers(problem, ""), func() {
			ui.Text(func() string { return text(problem.Get()) }).Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(s.Palette.Danger))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.44))).AccessHidden(true)
		toolCallFooter(func() {
			button.Button(text("callSecretDeny"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
				OnClick(func() {
					if r.phase == "pending" {
						seed.Set("")
						finish(nil)
					}
				})
			button.Button(text("callSecretGrant"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small}}).Disabled(func() bool { return !generate.Get() && seed.Get() == "" }).
				OnClick(func() {
					if r.phase != "pending" {
						return
					}
					result, errKey := signInventory(&signingDraft{seed: seed.Peek(), generate: generate.Peek()})
					if errKey != "" {
						problem.Set(errKey)
						return
					}
					seed.Set("")
					finish(result)
				})
		})
	})
}
