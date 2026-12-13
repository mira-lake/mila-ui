package kernelbase

// PathOpKind identifies a UI-independent vector path command.
type PathOpKind uint8

const (
	// PathMoveTo starts a subpath at (X, Y).
	PathMoveTo PathOpKind = iota
	// PathLineTo adds a straight line segment to (X, Y).
	PathLineTo
	// PathQuadTo adds a quadratic Bezier curve with control (X1, Y1) to (X, Y).
	PathQuadTo
	// PathCubeTo adds a cubic Bezier curve with controls (X1, Y1), (X2, Y2) to (X, Y).
	PathCubeTo
	// PathClose closes the current subpath.
	PathClose
)

// PathOp is a single UI-independent vector path command.
type PathOp struct {
	Kind                 PathOpKind
	X1, Y1, X2, Y2, X, Y float32
}
