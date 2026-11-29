package gallery

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

// Only public outcomes belong in the conversation. The original recorded
// decline has no known target. Starting a signing request is a separate action.
type secretRequestReplay struct {
	open     bool
	attempts []*signingRequest
}

type signingRequest struct {
	phase     string
	open      bool
	signature *inventorySignature
	execution sessionRowState
}

// The editor owns the draft only while the pending detail is mounted.
type signingDraft struct {
	seed     string
	generate bool
	problem  string
}

func (d *signingDraft) Close() error {
	*d = signingDraft{}
	return nil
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

func (r *secretRequestReplay) render(c *ui.Context, width float32, m inventoryMaterial, prefs *toolCallIconSettings) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: text("callHeadSecretName"), NameWidth: width, Icon: icons.KeyRound(), IconColor: prefs.colorForCategory(c.Theme(), "interaction"), BusyIconAccent: prefs.busyIconAccentEnabled(), Summary: m.headerSummary(c.Locale()), Status: text(inventoryStatus(m))}
	applyToolCallOutcome(c, &o, m.Status)
	o.Detail = func() {
		secretRequestTimes(c, m)
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.44)).AccessHidden(true)
		toolCallFooter(c, func() {
			pending := len(r.attempts) > 0 && r.attempts[len(r.attempts)-1].phase == "pending"
			button.Button(c.Key("new-signing-request"), text("callSecretRequest"), button.Options{Icon: icons.KeyRound(), Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: pending}}).
				OnClick(func() {
					if len(r.attempts) == 0 || r.attempts[len(r.attempts)-1].phase != "pending" {
						r.open = false
						r.attempts = append(r.attempts, &signingRequest{phase: "pending", open: true})
					}
				})
		})
	}
	card.ToolCall(c.Key("secret-history"), &r.open, o)
	for _, attempt := range r.attempts {
		attempt.render(c, width, prefs)
	}
}

func (r *signingRequest) render(c *ui.Context, width float32, prefs *toolCallIconSettings) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	status := "callNeedsInput"
	if r.phase == "approved" {
		status = "callSecretGranted"
	} else if r.phase == "denied" {
		status = "callDenied"
	}
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: text("callHeadSecretName"), NameWidth: width, Icon: icons.KeyRound(), IconColor: prefs.colorForCategory(c.Theme(), "interaction"), BusyIconAccent: prefs.busyIconAccentEnabled(), Summary: "inventory.json · Ed25519", Status: text(status)}
	applyToolCallOutcome(c, &o, r.phase)
	o.Detail = func() {
		switch r.phase {
		case "pending":
			r.editor(c)
		case "approved":
			ui.Text(c, text("callSecretUsed")).FillWidth().FontSize(13).TextColor(c.Theme().TextMuted)
		case "denied":
			ui.Text(c, text("callSecretDeclined")).FillWidth().FontSize(13).TextColor(c.Theme().TextMuted)
		}
	}
	card.ToolCall(c.Key(r), &r.open, o)
	if r.signature != nil {
		card.ToolCall(c.Key(&r.execution), &r.execution.open, card.ToolCallOptions{
			Style: prefs.selectedCardStyle(),
			Name:  text("callSecretSign"), NameWidth: width, Summary: r.signature.File, Icon: icons.FileCheck(), IconColor: prefs.colorForCategory(c.Theme(), "command"), Succeeded: true, Status: text("callDone"),
			Detail: func() {
				r.execution.feedback(c, "signature", "json", r.signature.formatted)
			},
		})
	}
}

func (r *signingRequest) editor(c *ui.Context) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	form := ui.Column(c.Key("signing-request")).FillWidth().MinWidth(0).Gap(9)
	d := ui.Local(form, "private-entry", func() signingDraft { return signingDraft{} })
	form.Children(func() {
		ui.Text(c, text("callSecretPurpose")).FillWidth().FontSize(14).FontWeight(550).LineHeight(1.45)
		ui.Text(c, text("callSecretScope")).FillWidth().FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, text("callSecretField")).Grow(1).FontSize(13)
			mode := "callSecretGenerate"
			if d.generate {
				mode = "callSecretManual"
			}
			button.Button(c.Key("key-source"), text(mode), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
				OnClick(func() { *d = signingDraft{generate: !d.generate} })
		})
		if d.generate {
			ui.Text(c, text("callSecretEphemeral")).FillWidth().FontSize(13).TextColor(c.Theme().TextMuted)
		} else {
			input.PasswordInput(c.Key("private-seed"), &d.seed, input.Options{Label: text("callSecretField"), Placeholder: text("callSecretFormat"), Icon: icons.LockKeyhole(), Size: button.Small, Invalid: d.problem != ""}).
				OnChange(func() { d.problem = "" })
		}
		if d.problem != "" {
			ui.Text(c, text(d.problem)).FillWidth().FontSize(13).TextColor(c.Theme().Danger)
		}
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.44)).AccessHidden(true)
		toolCallFooter(c, func() {
			button.Button(c.Key("decline-secret"), text("callSecretDeny"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
				OnClick(func() {
					if r.phase == "pending" {
						*d = signingDraft{}
						r.phase = "denied"
					}
				})
			button.Button(c.Key("grant-secret"), text("callSecretGrant"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small, Disabled: !d.generate && d.seed == ""}}).
				OnClick(func() {
					if r.phase != "pending" {
						return
					}
					result, problem := signInventory(d)
					if problem != "" {
						d.problem = problem
						return
					}
					*d = signingDraft{}
					r.phase, r.signature = "approved", result
				})
		})
	})
}
