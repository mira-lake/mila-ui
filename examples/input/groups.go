package inputexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// GroupModel holds host-owned signals for input group examples.
type GroupModel struct {
	Area           *ui.Signal[string]
	Phone          *ui.Signal[string]
	Province       *ui.Signal[string]
	Address        *ui.Signal[string]
	TextValue      *ui.Signal[string]
	TextSubmitted  *ui.Signal[string]
	TextBusy       *ui.Signal[bool]
	HostValue      *ui.Signal[string]
	HostSubmitted  *ui.Signal[string]
	HostBusy       *ui.Signal[bool]
	IconValue      *ui.Signal[string]
	IconSubmitted  *ui.Signal[string]
	IconBusy       *ui.Signal[bool]
	LabelValue     *ui.Signal[string]
	LabelSubmitted *ui.Signal[string]
	LabelBusy      *ui.Signal[bool]
}

// NumberModel holds host-owned signals for NumberInput-01 examples.
type NumberModel struct {
	Quantity *ui.Signal[string]
	Budget   *ui.Signal[string]
	Amount   *ui.Signal[string]
}

// InputGroup01 demonstrates a segmented phone input group.
//
//mila:example InputGroup-01
func InputGroup01(model *GroupModel) {
	// Initialize model.Area and model.Phone on the owning model.
	input.Group(prop.Str("Phone number"), []input.InputSegment{
		{
			ID:    "area",
			Value: model.Area,
			Width: 88,
			Options: input.Options{
				Label:       prop.Str("Area code"),
				Placeholder: prop.Str("Area code"),
			},
		},
		{
			ID:    "phone",
			Value: model.Phone,
			Options: input.Options{
				Label:       prop.Str("Phone number"),
				Placeholder: prop.Str("Phone number"),
			},
		},
	})
}

// InputGroup02 demonstrates inputs combined with text and icon action buttons.
//
//mila:example InputGroup-02
func InputGroup02(model *GroupModel) {
	// Input with text button
	input.ActionInput(model.TextValue, input.ActionInputOptions{
		Input: input.Options{
			Label:       prop.Str("Text to submit"),
			Placeholder: prop.Str("Enter text"),
		},
		Action:  prop.Str("Submit"),
		Variant: button.Primary,
		Busy:    model.TextBusy.Get,
		OnSubmit: func(text string) {
			model.TextSubmitted.Set(text)
		},
	})
	ui.Text(model.TextSubmitted).Role(ui.RoleStatus)

	// Protocol prefix and search button
	input.ActionInput(model.HostValue, input.ActionInputOptions{
		Input: input.Options{
			Label:       prop.Str("Website address (without protocol)"),
			Placeholder: prop.Str("example.com"),
			Prefix:      prop.Str("https://"),
		},
		Action:   prop.Str("Search"),
		Variant:  button.Neutral,
		Icon:     icons.Search,
		IconOnly: true,
		Busy:     model.HostBusy.Get,
		OnSubmit: func(text string) {
			model.HostSubmitted.Set(text)
		},
	})
	ui.Text(model.HostSubmitted).Role(ui.RoleStatus)
}

// InputGroup03 demonstrates a select dropdown paired with a text input.
//
//mila:example InputGroup-03
func InputGroup03(model *GroupModel) {
	// Initialize model.Province with choices[0] and model.Address on the owning model.
	choices := []string{"Zhejiang", "Jiangsu", "Shanghai"}
	input.SelectInput(model.Province, model.Address, input.SelectInputOptions{
		SelectLabel: prop.Str("Province"),
		Choices:     func() []string { return choices },
		Input: input.Options{
			Label:       prop.Str("Street address"),
			Placeholder: prop.Str("Enter a street address"),
		},
	})
}

// InputGroup04 demonstrates action inputs with host-controlled busy progress states.
//
//mila:example InputGroup-04
func InputGroup04(model *GroupModel) {
	// Icon action with progress
	input.ActionInput(model.IconValue, input.ActionInputOptions{
		Input: input.Options{
			Label:       prop.Str("Search terms"),
			Placeholder: prop.Str("Enter search terms"),
		},
		Action:   prop.Str("Search"),
		Variant:  button.Primary,
		Icon:     icons.Search,
		IconOnly: true,
		Progress: true,
		Busy:     model.IconBusy.Get,
		OnSubmit: func(text string) {
			model.IconSubmitted.Set(text)
			model.IconBusy.Set(true)
		},
	})
	ui.Text(model.IconSubmitted).Role(ui.RoleStatus)
	checkbox.Checkbox(model.IconBusy, checkbox.Options{Label: prop.Str("Processing")})

	// Text action with progress
	input.ActionInput(model.LabelValue, input.ActionInputOptions{
		Input: input.Options{
			Label:       prop.Str("Search terms"),
			Placeholder: prop.Str("Enter search terms"),
		},
		Action:   prop.Str("Search"),
		Variant:  button.Primary,
		Progress: true,
		Busy:     model.LabelBusy.Get,
		OnSubmit: func(text string) {
			model.LabelSubmitted.Set(text)
			model.LabelBusy.Set(true)
		},
	})
	ui.Text(model.LabelSubmitted).Role(ui.RoleStatus)
	checkbox.Checkbox(model.LabelBusy, checkbox.Options{Label: prop.Str("Processing")})
}

// CodeInput01 demonstrates numeric and uppercase alphanumeric verification code inputs.
//
//mila:example CodeInput-01
func CodeInput01(digitCode, upperCode *codeinput.State) {
	// Retain digitCode and upperCode via codeinput.NewState(6) on the owning model.
	// Six-digit verification code
	codeinput.Input(digitCode, codeinput.Options{
		Label: prop.Str("Numeric verification code"),
	}).Key("verification-code-digits")
	// digitCode.Complete() checks slots; digitCode.Value() reads current text.
	// Completion does not perform verification or submit automatically.

	// Uppercase letters and numbers
	codeinput.Input(upperCode, codeinput.Options{
		Label:     prop.Str("Alphanumeric verification code"),
		Uppercase: true,
	}).Key("verification-code-uppercase")
	// upperCode.Complete() checks slots; upperCode.Value() reads current text.
	// Completion does not perform verification or submit automatically.
}

// NumberInput01 demonstrates whole-number, rolling-digit, and exact decimal inputs.
//
//mila:example NumberInput-01
func NumberInput01(model *NumberModel) {
	// Whole-number steps
	numberinput.DecimalInput(model.Quantity, numberinput.DecimalInputOptions{
		Label: prop.Str("Quantity"), Min: "0", Max: "10", Step: "1",
	})

	// Rolling digit stepper
	numberinput.NumberInput(model.Budget, numberinput.NumberOptions{
		Label:  prop.Str("Monthly budget"),
		Prefix: prop.Str("$"),
		Min:    "0.00",
		Max:    "500.00",
		Step:   "1.00",
		Scrub:  true,
	})

	// Exact decimal steps
	numberinput.DecimalInput(model.Amount, numberinput.DecimalInputOptions{
		Label: prop.Str("Exact amount"), Min: "0.00", Max: "100.00", Step: "0.05",
	})
}
