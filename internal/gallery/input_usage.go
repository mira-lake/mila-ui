package gallery

func propBoolExpr(v bool) string {
	if v {
		return "prop.True"
	}
	return "prop.False"
}
