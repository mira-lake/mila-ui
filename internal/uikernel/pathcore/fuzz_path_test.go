package pathcore

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// hasIllegalWindowsColon reports whether a Windows path contains a ':' outside
// a valid leading ASCII drive prefix (for example "K:" or "C:\repo\C:\foo").
func hasIllegalWindowsColon(s string) bool {
	rest := s
	if HasWindowsDrive(windowsSegment(s)) {
		rest = s[2:]
	}
	return strings.IndexByte(rest, ':') >= 0
}

func FuzzNormalizeAndPathOps(f *testing.F) {
	f.Add("/a/b/../c/./d/", "/a", uint8(1))
	f.Add("~/work/./sub/../leaf", "~", uint8(1))
	f.Add(`C:\Users\Dev\..\Docs\file.txt`, `c:/users`, uint8(2))
	f.Add(`\\server\share\a\..\b\`, `\\SERVER\SHARE`, uint8(2))
	f.Add(`c:`, `C:\`, uint8(2))
	f.Add(`../..\a/b`, `/root`, uint8(0))
	f.Add("C:/fake-posix-drive/sub", "/base", uint8(1))
	f.Add("   ", "/base", uint8(0))
	f.Add("a/\x00/b\xff/..", "/base", uint8(1))
	f.Add(`\\server\share\İ\k`, `\\SERVER\SHARE\i\K`, uint8(2))
	f.Add(`C:\ß\foo`, `C:\SS\FOO`, uint8(2))
	f.Add(`C:\K\foo`, `C:\k\FOO`, uint8(2))
	f.Add("   /a", "/base", uint8(1))
	f.Add("\t\\a", `C:\base`, uint8(2))
	f.Add("C: /a", "/base", uint8(1))
	f.Add(`/repo/\foo`, "/repo", uint8(0))
	f.Add(`/repo/\\srv\share`, "/repo", uint8(0))
	f.Add(`~/\foo`, "~", uint8(0))
	f.Add(`~/a\b`, "~", uint8(0))
	f.Add(`C:\foo`, "/repo", uint8(0))
	f.Add(`\\srv\share`, "/repo", uint8(0))
	f.Add(`~\a\b`, "/repo", uint8(0))
	f.Add(`/repo/~\a\b`, "/repo", uint8(0))
	f.Add(" /../\\\\srv\\share", "/repo", uint8(0))
	f.Add(" /../a\\b/c", "/repo", uint8(0))
	f.Add("K:", `C:\`, uint8(2))
	f.Add(`C:\repo\C:\foo`, `C:\repo`, uint8(2))

	f.Fuzz(func(t *testing.T, raw, base string, styleRaw uint8) {
		if len(raw) > 2048 || len(base) > 1024 {
			return
		}
		style := Style(styleRaw % 3)
		resolved := ResolveStyle(style, raw)

		// Normalize idempotence always holds under a fixed resolved style.
		n1 := Normalize(raw, resolved)
		n2 := Normalize(n1, resolved)
		if n2 != n1 {
			t.Fatalf("Normalize not idempotent for raw=%q style=%v: n1=%q n2=%q", raw, resolved, n1, n2)
		}
		// Under StyleAuto, protected POSIX relative spellings must stay POSIX
		// and idempotent; any input whose detected style remains stable after
		// one pass must also be idempotent on re-entry.
		auto1 := Normalize(raw, StyleAuto)
		if isProtectedPOSIXRelative(auto1) {
			if DetectStyle(auto1) != StylePOSIX || Normalize(auto1, StyleAuto) != auto1 {
				t.Fatalf("protected POSIX relative %q unstable under StyleAuto (detect=%v, re-norm=%q)",
					auto1, DetectStyle(auto1), Normalize(auto1, StyleAuto))
			}
		} else if auto1 != "" && DetectStyle(auto1) == DetectStyle(raw) {
			if auto2 := Normalize(auto1, StyleAuto); auto2 != auto1 {
				t.Fatalf("Normalize(StyleAuto) not idempotent on style-stable raw=%q: %q -> %q", raw, auto1, auto2)
			}
		}

		// WithTrailingSep idempotence and Normalize round-trip.
		wt1 := WithTrailingSep(raw, resolved)
		wt2 := WithTrailingSep(wt1, resolved)
		if wt2 != wt1 {
			t.Fatalf("WithTrailingSep not idempotent for raw=%q style=%v: %q -> %q", raw, resolved, wt1, wt2)
		}
		if Normalize(wt1, resolved) != n1 {
			t.Fatalf("Normalize(WithTrailingSep(%q))=%q != Normalize=%q (style=%v)", raw, Normalize(wt1, resolved), n1, resolved)
		}

		// NormalizeDrillPrefix safety on all inputs; strict idempotence on valid
		// Windows paths without illegal non-drive colons (e.g. "K:" folding to "k:").
		dp1 := NormalizeDrillPrefix(raw, resolved)
		dp2 := NormalizeDrillPrefix(dp1, resolved)
		if resolved != StyleWindows || !hasIllegalWindowsColon(raw) {
			if dp2 != dp1 {
				t.Fatalf("NormalizeDrillPrefix not idempotent for raw=%q style=%v: %q -> %q", raw, resolved, dp1, dp2)
			}
		}

		// EqualPath reflexivity, symmetry, and agreement with CanonicalPathKey.
		if !EqualPath(raw, raw, resolved) {
			t.Fatalf("EqualPath not reflexive for %q style=%v", raw, resolved)
		}
		eqAB := EqualPath(raw, base, resolved)
		eqBA := EqualPath(base, raw, resolved)
		if eqAB != eqBA {
			t.Fatalf("EqualPath not symmetric for (%q, %q) style=%v: %v != %v", raw, base, resolved, eqAB, eqBA)
		}
		keyA := CanonicalPathKey(raw, resolved)
		keyB := CanonicalPathKey(base, resolved)
		if eqAB != (keyA == keyB) {
			t.Fatalf("EqualPath(%q, %q, %v)=%v disagrees with CanonicalPathKey (%q == %q)",
				raw, base, resolved, eqAB, keyA, keyB)
		}

		// Parent walk: full termination check on moderate depth (<=64 segments),
		// bounded spot-check on very deep paths to avoid O(D^2) slow seeds.
		sep := Separator(resolved)
		depth := strings.Count(n1, sep)
		cur := n1
		stepLimit := depth + 4
		requireStop := true
		if depth > 64 {
			stepLimit = 8
			requireStop = false
		}
		stopped := false
		for range stepLimit {
			p, changed := Parent(cur, resolved)
			if Normalize(p, resolved) != p {
				t.Fatalf("Parent(%q, %v) returned non-normalized path %q (Normalize=%q)",
					cur, resolved, p, Normalize(p, resolved))
			}
			if !changed {
				if p != cur {
					t.Fatalf("Parent(%q) changed=false but returned %q", cur, p)
				}
				stopped = true
				break
			}
			if p == cur {
				t.Fatalf("Parent(%q) changed=true but returned same path", cur)
			}
			cur = p
		}
		if requireStop && !stopped {
			t.Fatalf("Parent walk did not terminate from %q (style=%v)", n1, resolved)
		}

		// JoinRoot & RelativeToRoot invariants.
		joined := JoinRoot(base, raw, style)
		if raw == "" && joined != "" {
			t.Fatalf("JoinRoot(%q, \"\", %v) = %q", base, style, joined)
		}
		if base == "" && joined != raw {
			t.Fatalf("JoinRoot(\"\", %q, %v) = %q", raw, style, joined)
		}
		// Independent check that explicit Windows anchors pass through JoinRoot unchanged under StyleAuto.
		rawTrimRight := strings.TrimRight(raw, " ")
		hasWinAnchor := HasWindowsDrive(rawTrimRight) || strings.HasPrefix(rawTrimRight, `\\`) || strings.HasPrefix(rawTrimRight, `~\`)
		if style == StyleAuto && raw != "" && hasWinAnchor && joined != raw {
			t.Fatalf("JoinRoot(%q, %q, StyleAuto) rewrote explicit Windows anchor to %q", base, raw, joined)
		}

		rel := RelativeToRoot(base, raw, style)
		if raw == "" && rel != "" {
			t.Fatalf("RelativeToRoot(%q, \"\") = %q", base, rel)
		}
		if base == "" && rel != raw {
			t.Fatalf("RelativeToRoot(\"\", %q) = %q", raw, rel)
		}
		if rel != raw && raw != "" && base != "" {
			resPair := resolveRootStyle(style, base, raw)
			// Skip round-trip only when a Windows path contains an illegal ':'
			// component inside the extracted tail (which cannot be a valid Windows name).
			if resPair != StyleWindows || (!hasIllegalWindowsColon(raw) && !hasIllegalWindowsColon(rel)) {
				if resPair == StylePOSIX && isProtectedPOSIXRelative(rel) {
					if normRel := Normalize(rel, StyleAuto); normRel != rel {
						t.Fatalf("protected RelativeToRoot(%q, %q)=%q lost spelling under Normalize(StyleAuto)=%q",
							base, raw, rel, normRel)
					}
				}
				joinedBack := JoinRoot(base, rel, style)
				if !EqualPath(joinedBack, raw, resPair) {
					t.Fatalf("JoinRoot(base=%q, RelativeToRoot=%q, %v)=%q != raw=%q",
						base, rel, style, joinedBack, raw)
				}
			}
		}

		// CompactHome & SplitInput & StepUpSegment & display/literal safety checks.
		comp := CompactHome(raw, base, style)
		if utf8.ValidString(raw) && utf8.ValidString(base) && !utf8.ValidString(comp) {
			t.Fatalf("CompactHome broke UTF-8: %q", comp)
		}

		parts := SplitInput(raw, base, style)
		if parts.Style != StylePOSIX && parts.Style != StyleWindows {
			t.Fatalf("SplitInput returned unresolved style: %+v", parts)
		}
		if Normalize(parts.Dir, parts.Style) != parts.Dir {
			t.Fatalf("SplitInput(%q, %q, %v) returned non-normalized Dir=%q (Normalize=%q)",
				raw, base, style, parts.Dir, Normalize(parts.Dir, parts.Style))
		}
		if strings.TrimSpace(raw) == "" {
			if parts.Query != "" || !parts.IsRelative {
				t.Fatalf("SplitInput blank input unexpected: %+v", parts)
			}
		}

		allowEmpty := styleRaw&4 != 0
		parentSep, exited, stepped := StepUpSegment(raw, resolved, allowEmpty)
		if stepped {
			if exited != n1 {
				t.Fatalf("StepUpSegment exited=%q != Normalize=%q", exited, n1)
			}
			if parentSep == "" {
				if !allowEmpty || IsAbsolute(exited, resolved) || baseNormalized(exited, resolved) != exited {
					t.Fatalf("StepUpSegment stepped to empty root for non-single-leaf %q (allowEmpty=%v)", exited, allowEmpty)
				}
			} else if !HasTrailingSeparator(parentSep, resolved) {
				t.Fatalf("StepUpSegment parentWithSep=%q missing trailing sep", parentSep)
			}
		}

		// No-panic smoke coverage on literal/display/size formatting helpers.
		_ = LiteralDir(raw)
		_ = LiteralBase(raw)
		_, _ = SplitDisplayPath(raw)
		_ = FormatCompactSize(int64(int8(styleRaw)) * 1024 * 1024)

		// CompactDirectory width contract on slash-separated paths.
		if utf8.ValidString(raw) {
			measure := func(s string) float32 { return float32(utf8.RuneCountInString(s)) }
			maxW := float32(styleRaw%20 + 1)
			out := CompactDirectory(raw, maxW, measure)
			if !utf8.ValidString(out) {
				t.Fatalf("CompactDirectory produced invalid UTF-8: %q", out)
			}
			if CompactDirectory(raw, float32(math.NaN()), measure) != raw {
				t.Fatal("CompactDirectory altered input on NaN maxWidth")
			}
			if CompactDirectory(raw, -1, measure) != raw {
				t.Fatal("CompactDirectory altered input on negative maxWidth")
			}
		}
	})
}

func FuzzBreadcrumbsAndValidation(f *testing.F) {
	f.Add("/home/user/projects/a/b/c/d", "/home/user", "folder", uint8(1), uint8(2))
	f.Add(`C:\Users\Dev\a\b\c\d\e`, `c:\users\dev`, "CON.txt", uint8(2), uint8(3))
	f.Add(`C:\k\a`, `C:\K`, "ok", uint8(2), uint8(0))
	f.Add(`\\server\share\x\y\z\w\v`, `\\server\share`, "aux ", uint8(2), uint8(1))
	f.Add("a/b/c/d/e/f", "", ".hidden", uint8(1), uint8(0))
	f.Add("C: /a/b/c/d/e", "", "ExistingDir", uint8(1), uint8(0))
	f.Add("   /a/b/c/d/e/f", "", "existingdir", uint8(2), uint8(0))
	f.Add("\t\\a\\b\\c\\d\\e\\f", "", "CON", uint8(2), uint8(0))
	f.Add(" ", "", "bad/name", uint8(1), uint8(4))
	f.Add("/x", "/x", "..", uint8(1), uint8(1))

	f.Fuzz(func(t *testing.T, raw, homePath, entryName string, styleRaw, insertPos uint8) {
		if len(raw) > 2048 || len(homePath) > 1024 || len(entryName) > 256 {
			return
		}
		style := Style(styleRaw % 3)
		resolved := ResolveStyle(style, raw, homePath)
		norm := Normalize(raw, resolved)
		sep := Separator(resolved)

		full := Breadcrumbs(raw, homePath, style)
		compact := CompactBreadcrumbs(raw, homePath, style)

		if norm == "" {
			if full != nil || compact != nil {
				t.Fatalf("blank path returned breadcrumbs: full=%+v compact=%+v", full, compact)
			}
		} else {
			if len(full) == 0 {
				t.Fatalf("non-empty normalized path %q produced zero breadcrumbs", norm)
			}
			last := full[len(full)-1]
			if !EqualPath(last.Path, norm, resolved) {
				t.Fatalf("last breadcrumb path %q does not match normalized %q (style=%v)", last.Path, norm, resolved)
			}
			checkSeg := func(i int) {
				seg := full[i]
				if Normalize(seg.Path, resolved) != seg.Path {
					t.Fatalf("breadcrumb[%d].Path=%q is not normalized (Normalize=%q, style=%v)",
						i, seg.Path, Normalize(seg.Path, resolved), resolved)
				}
				if i == 0 {
					return
				}
				// Verify parent-child hierarchy using path/component semantics
				// (case-folding safe on Windows, where folded prefixes like "K"
				// vs "k" can differ in byte length).
				if seg.Label == ".." {
					wantPrev := strings.TrimSuffix(seg.Path, sep+"..")
					if !EqualPath(wantPrev, full[i-1].Path, resolved) {
						t.Fatalf("breadcrumb[%d] unresolved '..' parent %q != prev %q", i, wantPrev, full[i-1].Path)
					}
				} else {
					parent, changed := Parent(seg.Path, resolved)
					if !changed || !EqualPath(parent, full[i-1].Path, resolved) {
						t.Fatalf("breadcrumb[%d] parent(%q)=(%q,%v) != prev %q (style=%v)",
							i, seg.Path, parent, changed, full[i-1].Path, resolved)
					}
				}
			}
			// Check every segment for moderate depths; sample head, middle, and
			// tail for very deep paths to avoid quadratic full-prefix rescanning.
			if len(full) <= 32 {
				for i := range full {
					checkSeg(i)
				}
			} else {
				mid := len(full) / 2
				for _, i := range []int{0, 1, 2, 3, mid - 1, mid, mid + 1, len(full) - 4, len(full) - 3, len(full) - 2, len(full) - 1} {
					checkSeg(i)
				}
			}
			if len(full) <= 5 {
				if !slices.Equal(compact, full) {
					t.Fatalf("CompactBreadcrumbs len<=5 disagreed with Breadcrumbs:\ncompact=%+v\nfull   =%+v", compact, full)
				}
			} else {
				if len(compact) != 6 {
					t.Fatalf("CompactBreadcrumbs len=%d want 6 (full len=%d)", len(compact), len(full))
				}
				if compact[0] != full[0] || compact[1] != (Segment{}) || !slices.Equal(compact[2:], full[len(full)-4:]) {
					t.Fatalf("CompactBreadcrumbs structure mismatch:\ncompact=%+v\nfull   =%+v", compact, full)
				}
			}
		}

		// ValidateEntryName safety and contract checks.
		valStyle := StylePOSIX
		if style == StyleWindows {
			valStyle = StyleWindows
		}
		existing := []string{"ExistingDir", "notes.txt"}
		prob := ValidateEntryName(entryName, existing, valStyle)
		trimmed := CreationName(entryName, valStyle)

		hasControlOrSlash := false
		for _, r := range trimmed {
			if r < 0x20 || r == '/' {
				hasControlOrSlash = true
				break
			}
		}
		if hasControlOrSlash && strings.TrimSpace(trimmed) != "" && trimmed != "." && trimmed != ".." {
			if prob != NameInvalidChars {
				t.Fatalf("ValidateEntryName(%q, %v) = %v, want NameInvalidChars", entryName, valStyle, prob)
			}
		}
		if (trimmed == "." || trimmed == "..") && prob != NameDotSegment {
			t.Fatalf("ValidateEntryName(%q, %v) = %v, want NameDotSegment", entryName, valStyle, prob)
		}
		if strings.TrimSpace(trimmed) == "" && prob != NameEmpty {
			t.Fatalf("ValidateEntryName(%q, %v) = %v, want NameEmpty", entryName, valStyle, prob)
		}
		if valStyle == StyleWindows {
			if prob == NameOK && (strings.ContainsAny(trimmed, `\<>:"|?*`) || strings.HasSuffix(entryName, " ") || strings.HasSuffix(trimmed, ".")) {
				t.Fatalf("Windows ValidateEntryName accepted unsafe name %q", entryName)
			}
			// Explicit expected outcomes on reserved device names and case-folded duplicates.
			if (entryName == "CON.txt" || entryName == "aux " || entryName == "CON") && prob != NameReserved {
				t.Fatalf("Windows ValidateEntryName(%q) = %v, want NameReserved", entryName, prob)
			}
			if (entryName == "ExistingDir" || entryName == "existingdir") && prob != NameDuplicate {
				t.Fatalf("Windows ValidateEntryName(%q) = %v, want NameDuplicate", entryName, prob)
			}
		} else if entryName == "ExistingDir" && prob != NameDuplicate {
			t.Fatalf("POSIX ValidateEntryName(%q) = %v, want NameDuplicate", entryName, prob)
		}

		// Roots must never be considered creatable missing paths.
		if isRootNormalized(norm, resolved) && validMissingPath(norm, resolved) {
			t.Fatalf("validMissingPath(%q, %v) = true for root path", norm, resolved)
		}
		_ = IsHiddenLeaf(raw, resolved)

		// DetectInsertedDrillChar exact insertion oracle.
		if len(entryName) <= 64 {
			pos := int(insertPos) % (len(entryName) + 1)
			for _, ch := range []byte{'/', '\\', '>', 'a'} {
				cur := entryName[:pos] + string(ch) + entryName[pos:]
				allowGreater := styleRaw&8 != 0
				gotCh, gotOK := DetectInsertedDrillChar(entryName, cur, pos+1, valStyle, allowGreater)
				wantOK := ch == '/' || (ch == '\\' && valStyle == StyleWindows) || (ch == '>' && allowGreater)
				if gotOK != wantOK || (wantOK && gotCh != rune(ch)) {
					t.Fatalf("DetectInsertedDrillChar(%q -> %q, caret=%d, style=%v, allowGT=%v) = (%q, %v), want (%q, %v)",
						entryName, cur, pos+1, valStyle, allowGreater, gotCh, gotOK, rune(ch), wantOK)
				}
			}
		}
	})
}
