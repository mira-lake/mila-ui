package composercore

import (
	"strings"
	"unicode/utf8"
)

// CanonicalFullToken returns the canonical unshortened token for ref, falling
// back to Meta["path"] for mention references and finally to ref.Token.
func CanonicalFullToken(ref TrackedRef) string {
	if ref.FullToken != "" {
		return ref.FullToken
	}
	if ref.Trigger == TriggerMention && len(ref.Meta) > 0 {
		if rawPath := strings.TrimSpace(ref.Meta["path"]); rawPath != "" {
			prefix := "@"
			if strings.HasPrefix(rawPath, "@") {
				prefix = ""
			}
			dir := strings.EqualFold(ref.Category, "folder") ||
				strings.EqualFold(ref.Category, "dir") ||
				ref.Meta["directory"] == "true" ||
				strings.HasSuffix(ref.Token, "/") ||
				strings.HasSuffix(ref.Token, "\\")
			if dir && !strings.HasSuffix(rawPath, "/") && !strings.HasSuffix(rawPath, "\\") {
				if strings.Contains(rawPath, "\\") && !strings.Contains(rawPath, "/") {
					rawPath += "\\"
				} else {
					rawPath += "/"
				}
			}
			variantSuffix := ""
			if v := strings.TrimSpace(ref.Variant); v != "" {
				variantSuffix = "(" + v + ")"
			}
			return prefix + rawPath + variantSuffix
		}
	}
	return ref.Token
}

type parsedRefPath struct {
	shortenable bool
	prefix      string
	segments    []string
	sep         string
	dirSuffix   string
	variant     string
	full        string
}

func parseShortenableRef(ref TrackedRef) parsedRefPath {
	full := CanonicalFullToken(ref)
	p := parsedRefPath{full: full}
	if full == "" || (ref.Trigger != TriggerMention && ref.Trigger != TriggerSkill) {
		return p
	}
	trigRune := TriggerRune(ref.Trigger)
	body := full
	if trigRune != 0 {
		prefix := string(trigRune)
		if strings.HasPrefix(body, prefix) {
			p.prefix = prefix
			body = strings.TrimPrefix(body, prefix)
		}
	}
	if v := strings.TrimSpace(ref.Variant); v != "" {
		suffix := "(" + v + ")"
		if strings.HasSuffix(body, suffix) {
			p.variant = suffix
			body = strings.TrimSuffix(body, suffix)
		}
	}
	sep := "/"
	if strings.Contains(body, "\\") && !strings.Contains(body, "/") {
		sep = "\\"
	}
	if strings.HasSuffix(body, "/") {
		p.dirSuffix = "/"
		body = strings.TrimRight(body, "/")
	} else if strings.HasSuffix(body, "\\") {
		p.dirSuffix = "\\"
		body = strings.TrimRight(body, "\\")
	}
	if body == "" {
		return p
	}
	rawParts := strings.FieldsFunc(body, func(r rune) bool {
		return r == '/' || r == '\\'
	})
	segments := make([]string, 0, len(rawParts))
	for _, seg := range rawParts {
		if seg != "" {
			segments = append(segments, seg)
		}
	}
	if len(segments) == 0 {
		return p
	}
	p.shortenable = true
	p.segments = segments
	p.sep = sep
	return p
}

func (p parsedRefPath) tokenAtDepth(depth int) string {
	if !p.shortenable || len(p.segments) <= 1 || depth >= len(p.segments) {
		return p.full
	}
	if depth < 1 {
		depth = 1
	}
	start := len(p.segments) - depth
	return p.prefix + strings.Join(p.segments[start:], p.sep) + p.dirSuffix + p.variant
}

// ShortenToken returns the compact leaf-segment token for a path-like mention
// or skill token without cross-reference disambiguation. Non-path triggers and
// single-segment tokens are returned unchanged.
func ShortenToken(trigger TriggerKind, fullToken, variant string) string {
	parsed := parseShortenableRef(TrackedRef{
		Trigger:   trigger,
		Token:     fullToken,
		FullToken: fullToken,
		Variant:   variant,
	})
	return parsed.tokenAtDepth(1)
}

// FormatShortTokens computes the shortest unambiguous inline display token for
// each reference in refs. Path-like '@' mentions and '$' skills collapse to
// their leaf segment when unique; references sharing a short name but pointing
// to distinct canonical targets automatically expand by the minimum trailing
// directory segments needed to distinguish them. Repeated references to the
// exact same canonical target do not conflict with each other.
func FormatShortTokens(refs []TrackedRef) []string {
	if len(refs) == 0 {
		return nil
	}
	parsed := make([]parsedRefPath, len(refs))
	depths := make([]int, len(refs))
	tokens := make([]string, len(refs))
	for i, ref := range refs {
		parsed[i] = parseShortenableRef(ref)
		depths[i] = 1
		tokens[i] = parsed[i].tokenAtDepth(1)
	}

	type groupKey struct {
		trigger TriggerKind
		token   string
	}
	for {
		groups := make(map[groupKey][]int, len(refs))
		for i, ref := range refs {
			if !parsed[i].shortenable {
				continue
			}
			k := groupKey{trigger: ref.Trigger, token: tokens[i]}
			groups[k] = append(groups[k], i)
		}

		progressed := false
		for _, indices := range groups {
			if len(indices) < 2 {
				continue
			}
			firstFull := parsed[indices[0]].full
			distinct := false
			for _, idx := range indices[1:] {
				if parsed[idx].full != firstFull {
					distinct = true
					break
				}
			}
			if !distinct {
				continue
			}
			for _, idx := range indices {
				if depths[idx] < len(parsed[idx].segments) {
					depths[idx]++
					nextTok := parsed[idx].tokenAtDepth(depths[idx])
					if nextTok != tokens[idx] {
						tokens[idx] = nextTok
						progressed = true
					}
				}
			}
		}
		if !progressed {
			break
		}
	}
	return tokens
}

// RewriteRefTokens rewrites validated tracked references in text to either
// their shortest unambiguous inline forms (shortMode=true) or their canonical
// full tokens (shortMode=false), remapping rune selection bounds across every
// changed span. When no token changes, it returns the original inputs with
// changed=false.
func RewriteRefTokens(
	text string,
	refs []TrackedRef,
	shortMode bool,
	selStart, selEnd int,
) (newText string, newRefs []TrackedRef, newSelStart, newSelEnd int, changed bool) {
	if text == "" || len(refs) == 0 {
		return text, refs, selStart, selEnd, false
	}
	valid := ValidateRefs(text, refs)
	if len(valid) == 0 {
		return text, refs, selStart, selEnd, false
	}

	var targets []string
	if shortMode {
		targets = FormatShortTokens(valid)
	} else {
		targets = make([]string, len(valid))
		for i, r := range valid {
			targets[i] = CanonicalFullToken(r)
		}
	}

	anyChange := false
	for i, r := range valid {
		if targets[i] != "" && targets[i] != r.Token {
			anyChange = true
			break
		}
	}
	if !anyChange {
		return text, valid, selStart, selEnd, false
	}

	mapPos := func(pos int) int {
		delta := 0
		for i, r := range valid {
			target := targets[i]
			if target == "" {
				target = r.Token
			}
			oldRunes := r.RuneEnd - r.RuneStart
			newRunes := utf8.RuneCountInString(target)
			if pos <= r.RuneStart {
				return pos + delta
			}
			if pos < r.RuneEnd {
				if target == r.Token {
					return pos + delta
				}
				return r.RuneStart + delta + newRunes
			}
			delta += newRunes - oldRunes
		}
		return pos + delta
	}

	newSelStart = mapPos(selStart)
	newSelEnd = mapPos(selEnd)

	var b strings.Builder
	b.Grow(len(text))
	outRefs := make([]TrackedRef, len(valid))
	prevByte := 0
	prevRune := 0
	for i, r := range valid {
		target := targets[i]
		if target == "" {
			target = r.Token
		}
		gap := text[prevByte:r.ByteStart]
		b.WriteString(gap)
		prevRune += utf8.RuneCountInString(gap)

		newByteStart := b.Len()
		b.WriteString(target)
		newByteEnd := b.Len()
		targetRunes := utf8.RuneCountInString(target)

		updated := r
		updated.FullToken = CanonicalFullToken(r)
		updated.Token = target
		updated.ByteStart = newByteStart
		updated.ByteEnd = newByteEnd
		updated.RuneStart = prevRune
		updated.RuneEnd = prevRune + targetRunes
		updated.Meta = CloneMeta(r.Meta)
		outRefs[i] = updated

		prevByte = r.ByteEnd
		prevRune = updated.RuneEnd
	}
	b.WriteString(text[prevByte:])

	return b.String(), outRefs, newSelStart, newSelEnd, true
}
