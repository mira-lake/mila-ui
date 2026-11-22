package surface

// modalHeightBudget caps independently scrollable chrome so a long header and
// wrapped actions can both overflow without crowding out the body. These are
// limits: short headers and footers leave their unused space to the body.
func modalHeightBudget(height, closeHeight float32, hasBody, hasActions bool) (header, footer, body float32) {
	if hasBody {
		body = min(height/4, 64)
	}
	chrome := height - body
	if !hasActions {
		return chrome, 0, body
	}
	header = min(chrome, max(closeHeight, height*.3))
	footer = min(height/2, chrome-header)
	return header, footer, body
}
