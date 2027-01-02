package mdroundtrip

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func refSplitFrontmatter(raw string) (fm, body string, lines int) {
	parts := strings.SplitAfter(raw, "\n")
	if len(parts) < 2 || (parts[0] != "---\n" && parts[0] != "---\r\n") {
		return "", raw, 0
	}
	offset := len(parts[0])
	for i := 1; i < len(parts); i++ {
		line := parts[i]
		if line == "" {
			break
		}
		offset += len(line)
		trimmed := strings.TrimRight(strings.TrimSuffix(line, "\n"), " \t\r")
		if trimmed == "---" || trimmed == "..." {
			return raw[:offset], raw[offset:], i + 1
		}
	}
	return "", raw, 0
}

func refCountWordsAndRunes(s string) (words, runes int) {
	rs := []rune(strings.TrimSpace(s))
	inLatinWord := false
	for _, r := range rs {
		isStandalone := r == '\u30FC' || r == '\uFF70' ||
			unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
		switch {
		case isStandalone:
			inLatinWord = false
			words++
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			if !inLatinWord {
				words++
				inLatinWord = true
			}
		default:
			inLatinWord = false
		}
	}
	return words, len(rs)
}

func FuzzSplitJoinFrontmatter(f *testing.F) {
	f.Add("---\ntitle: demo\n---\n# body\n", "# extra")
	f.Add("---\r\na: 1\r\n... \t\r\nbody", "\r\nnext")
	f.Add("---\nunclosed\n", "")
	f.Add("---\nonly: meta\n---", "tail")
	f.Add("\n---\na: 1\n---\n", "\nbody")
	f.Add("----\na: 1\n----\n", "x")
	f.Add("", "")
	f.Add("---\n\xff\x00\n---\nbody", "x\xff")

	f.Fuzz(func(t *testing.T, raw, extraBody string) {
		if len(raw) > 4096 || len(extraBody) > 1024 {
			return
		}
		fm, body := SplitFrontmatter(raw)
		wantFM, wantBody, wantLines := refSplitFrontmatter(raw)
		if fm != wantFM || body != wantBody {
			t.Fatalf("SplitFrontmatter(%q) = (%q, %q), want (%q, %q)", raw, fm, body, wantFM, wantBody)
		}
		// Exact partition and lossless round-trip.
		if fm+body != raw {
			t.Fatalf("fm+body != raw: %q + %q != %q", fm, body, raw)
		}
		if joined := JoinFrontmatter(fm, body); joined != raw {
			t.Fatalf("JoinFrontmatter(SplitFrontmatter(%q)) = %q", raw, joined)
		}

		// Idempotence on extracted frontmatter.
		if fm != "" {
			fm2, body2 := SplitFrontmatter(fm)
			if fm2 != fm || body2 != "" {
				t.Fatalf("SplitFrontmatter(fm=%q) = (%q, %q), want (%q, \"\")", fm, fm2, body2, fm)
			}
		}

		// Report consistency with frontmatter metadata.
		rep := Inspect(raw)
		if rep.HasFrontmatter != (wantLines != 0) || rep.FrontmatterLines != wantLines {
			t.Fatalf("Inspect(%q) frontmatter = (%v, %d), want (%v, %d)",
				raw, rep.HasFrontmatter, rep.FrontmatterLines, wantLines != 0, wantLines)
		}

		// Arbitrary JoinFrontmatter boundary contract.
		j := JoinFrontmatter(raw, extraBody)
		switch {
		case raw == "":
			if j != extraBody {
				t.Fatalf("JoinFrontmatter(\"\", %q) = %q", extraBody, j)
			}
		case extraBody == "":
			if j != raw {
				t.Fatalf("JoinFrontmatter(%q, \"\") = %q", raw, j)
			}
		case strings.HasSuffix(raw, "\n") || strings.HasPrefix(extraBody, "\n") || strings.HasPrefix(extraBody, "\r\n"):
			if j != raw+extraBody {
				t.Fatalf("JoinFrontmatter(%q, %q) = %q, want direct concat", raw, extraBody, j)
			}
		default:
			if j != raw+"\n"+extraBody {
				t.Fatalf("JoinFrontmatter(%q, %q) = %q, want LF-separated concat", raw, extraBody, j)
			}
		}
	})
}

func FuzzInspectBlocksAndNormalization(f *testing.F) {
	f.Add("---\ntitle: a\n---\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n")
	f.Add("---\n---\n---\n<div>\n---\n")
	f.Add("> ```mermaid\n> graph TD\n> A-->B\n> ```\n")
	f.Add("<pre>\n| a | b |\n| - | - |\n```mermaid\n```\n</pre>\n")
	f.Add("1. - > 2) ```go\n   code\n   ```\n")
	f.Add(strings.Repeat("> ", 102) + "overflow\n```go\n```\n")
	f.Add("a\\|b|c\n-|-")
	f.Add("Paragraph\n<x-widget a='1' b=\"2\" c=3/>\n")
	f.Add("<!-- comment -->\n<?xml?>\n<!DOCTYPE html>\n<![CDATA[x]]>\n")
	f.Add("\xff\xfe\x00\r\n```\r~~~mermaid\r~~~\r")

	const richFMBody = "| A | B |\n| --- | --- |\n<div></div>\n\n```mermaid\ngraph TD\n```\n"
	const richFM = "---\n" + richFMBody + "---\n"
	if check := Inspect(richFMBody); check.CodeFenceCount != 1 || !check.HasTables || !check.HasHTMLBlocks || !check.HasMermaid {
		f.Fatalf("richFMBody must trigger all lossy features when parsed as body: %+v", check)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			return
		}
		rep := Inspect(raw)
		if rep2 := Inspect(raw); rep != rep2 {
			t.Fatalf("Inspect not deterministic: %+v != %+v", rep, rep2)
		}
		if rep.CodeFenceCount < 0 || rep.FrontmatterLines < 0 {
			t.Fatalf("negative counts in Report: %+v", rep)
		}
		if rep.HasMermaid && rep.CodeFenceCount == 0 && !(rep.HasTables && rep.HasHTMLBlocks) {
			t.Fatalf("HasMermaid without CodeFenceCount or overflow: %+v for %q", rep, raw)
		}

		// Wrapping body with a rich frontmatter whose lines trigger tables,
		// HTML blocks, and Mermaid fences when parsed as body must yield
		// identical body feature flags (even when body itself begins with a
		// second frontmatter delimiter).
		_, body := SplitFrontmatter(raw)
		wrapped := Inspect(richFM + body)
		if !wrapped.HasFrontmatter || wrapped.FrontmatterLines != 9 {
			t.Fatalf("wrapped frontmatter mismatch: %+v", wrapped)
		}
		if wrapped.CodeFenceCount != rep.CodeFenceCount ||
			wrapped.HasTables != rep.HasTables ||
			wrapped.HasHTMLBlocks != rep.HasHTMLBlocks ||
			wrapped.HasMermaid != rep.HasMermaid {
			t.Fatalf("Inspect(richFM+body)=%+v disagrees with Inspect(raw)=%+v for raw=%q", wrapped, rep, raw)
		}

		// Directly inspecting body agrees with raw whenever body does not open
		// a second frontmatter block that Inspect(body) would strip again.
		if secondFM, _ := SplitFrontmatter(body); secondFM == "" {
			bodyRep := Inspect(body)
			if rep.CodeFenceCount != bodyRep.CodeFenceCount ||
				rep.HasTables != bodyRep.HasTables ||
				rep.HasHTMLBlocks != bodyRep.HasHTMLBlocks ||
				rep.HasMermaid != bodyRep.HasMermaid {
				t.Fatalf("Inspect(raw)=%+v disagrees with Inspect(body)=%+v for raw=%q", rep, bodyRep, raw)
			}

			// LF -> CRLF line ending normalization equivalence on CR-free body
			// with no leading frontmatter.
			if !strings.ContainsRune(body, '\r') {
				crlf := strings.ReplaceAll(body, "\n", "\r\n")
				crlfRep := Inspect(crlf)
				if crlfRep != bodyRep {
					t.Fatalf("LF vs CRLF Inspect mismatch:\nLF  =%+v\nCRLF=%+v\nbody=%q", bodyRep, crlfRep, body)
				}
			}
		}

		// Content wrapped inside a tilde fence without any tilde byte must
		// shield inner tables/HTML/mermaid.
		if !strings.ContainsRune(raw, '~') {
			fenced := "~~~\n" + raw + "\n~~~\n"
			fencedRep := Inspect(fenced)
			if fencedRep.HasFrontmatter || fencedRep.CodeFenceCount != 1 ||
				fencedRep.HasTables || fencedRep.HasHTMLBlocks || fencedRep.HasMermaid {
				t.Fatalf("tilde fence failed to shield inner content: %+v for raw=%q", fencedRep, raw)
			}
		}
	})
}

func FuzzCountWordsAndRunes(f *testing.F) {
	f.Add("", "")
	f.Add("  Hello, world! Go 1.27  ", "你好世界")
	f.Add("スーパーAI", "ｶｰAI")
	f.Add("한글テスト漢字", "123abc---xyz")
	f.Add(" \t\n\r ", "\u00a0word\u3000词")
	f.Add("invalid\xffutf8\xfe", "a\x00b")

	f.Fuzz(func(t *testing.T, a, b string) {
		if len(a) > 2048 || len(b) > 2048 {
			return
		}
		checkOracle := func(s string) (int, int) {
			gotW, gotR := CountWordsAndRunes(s)
			wantW, wantR := refCountWordsAndRunes(s)
			if gotW != wantW || gotR != wantR {
				t.Fatalf("CountWordsAndRunes(%q) = (%d, %d), want (%d, %d)", s, gotW, gotR, wantW, wantR)
			}
			if gotR != utf8.RuneCountInString(strings.TrimSpace(s)) {
				t.Fatalf("rune count %d != RuneCountInString(TrimSpace(%q))", gotR, s)
			}
			if gotW < 0 || gotR < 0 || gotW > gotR {
				t.Fatalf("invalid bounds for %q: words=%d runes=%d", s, gotW, gotR)
			}
			return gotW, gotR
		}

		wa, ra := checkOracle(a)
		wb, rb := checkOracle(b)

		// Leading/trailing whitespace invariance.
		wPad, rPad := CountWordsAndRunes(" \t\n\r" + a + "\r\n\t ")
		if wPad != wa || rPad != ra {
			t.Fatalf("whitespace padding altered CountWordsAndRunes(%q): (%d,%d) != (%d,%d)", a, wPad, rPad, wa, ra)
		}

		// Word additivity across an explicit space separator when both sides are non-blank.
		ta := strings.TrimSpace(a)
		tb := strings.TrimSpace(b)
		if ta != "" && tb != "" {
			wBoth, rBoth := CountWordsAndRunes(ta + " " + tb)
			if wBoth != wa+wb || rBoth != ra+1+rb {
				t.Fatalf("additivity failed for (%q, %q): got=(%d,%d) want=(%d,%d)",
					ta, tb, wBoth, rBoth, wa+wb, ra+1+rb)
			}
		}
	})
}
