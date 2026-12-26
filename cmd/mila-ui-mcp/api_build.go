package main

import (
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

type declarationBuild struct {
	Constraint string `json:"constraint"`
	Source     string `json:"source"`
}

func fileDeclarationBuild(tf *token.File, file *ast.File) (*declarationBuild, error) {
	expr, err := headerConstraint(tf, file)
	if err != nil {
		return nil, err
	}
	for _, imp := range file.Imports {
		if name, _ := strconv.Unquote(imp.Path.Value); name == "C" {
			expr = andConstraint(expr, &constraint.TagExpr{Tag: "cgo"})
			break
		}
	}
	expr = andConstraint(expr, filenameConstraint(tf.Name()))
	if expr == nil {
		return nil, nil
	}
	return &declarationBuild{Constraint: expr.String(), Source: tf.Name()}, nil
}

func headerConstraint(tf *token.File, file *ast.File) (constraint.Expr, error) {
	var modern, legacy constraint.Expr
	var previousEndLine int
	legacyHeader := true
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		// Legacy build lines must precede a blank line and any block comment.
		if group == file.Doc || slices.ContainsFunc(group.List, func(c *ast.Comment) bool {
			return strings.HasPrefix(c.Text, "/*")
		}) {
			legacyHeader = false
		}
		for _, c := range group.List {
			pos := tf.PositionFor(c.Pos(), false)
			ownLine := pos.Line > previousEndLine
			// Comment.End can precede the physical end of a CRLF block comment.
			previousEndLine = pos.Line + strings.Count(c.Text, "\n")
			switch {
			case ownLine && constraint.IsGoBuild(c.Text):
				if modern != nil {
					return nil, fmt.Errorf("%s: multiple //go:build comments", pos)
				}
				expr, err := constraint.Parse(c.Text)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pos, err)
				}
				modern = expr
			case legacyHeader && constraint.IsPlusBuild(c.Text):
				if expr, err := constraint.Parse(c.Text); err == nil {
					legacy = andConstraint(legacy, expr)
				}
			}
		}
	}
	if modern != nil {
		return modern, nil
	}
	return legacy, nil
}

// Go also constrains _GOOS, _GOARCH and _GOOS_GOARCH file names. These are
// the go/build filename tags, including historical targets accepted by Go.
var filenameOS = strings.Fields("aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 solaris wasip1 windows zos")
var filenameArch = strings.Fields("386 amd64 amd64p32 arm armbe arm64 arm64be loong64 mips mipsle mips64 mips64le mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x sparc sparc64 wasm")

func filenameConstraint(filename string) constraint.Expr {
	stem, _, _ := strings.Cut(path.Base(filename), ".")
	parts := strings.Split(stem, "_")
	if parts[len(parts)-1] == "test" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) < 2 {
		return nil
	}
	last := parts[len(parts)-1]
	tag := &constraint.TagExpr{Tag: last}
	if slices.Contains(filenameArch, last) {
		if n := len(parts); n >= 3 && slices.Contains(filenameOS, parts[n-2]) {
			return &constraint.AndExpr{X: &constraint.TagExpr{Tag: parts[n-2]}, Y: tag}
		}
		return tag
	}
	if slices.Contains(filenameOS, last) {
		return tag
	}
	return nil
}

func andConstraint(x, y constraint.Expr) constraint.Expr {
	if x == nil {
		return y
	}
	if y == nil || x.String() == y.String() {
		return x
	}
	return &constraint.AndExpr{X: x, Y: y}
}
