package workbench

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

// suggestProjectPrefix derives a deterministic 2-5 character lowercase prefix
// for worktree naming and compact path aliases.
func suggestProjectPrefix(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	words := splitASCIIProjectWords(trimmed)
	if len(words) == 0 {
		return "proj"
	}
	if len(words) == 1 {
		w := words[0]
		if len(w) <= 5 {
			return w
		}
		return w[:4]
	}
	var b strings.Builder
	for _, w := range words {
		if b.Len() >= 5 {
			break
		}
		b.WriteByte(w[0])
	}
	return b.String()
}

func splitASCIIProjectWords(s string) []string {
	var words []string
	var cur strings.Builder
	var prev rune
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if r > unicode.MaxASCII || !(unicode.IsLetter(r) || unicode.IsDigit(r)) {
			flush()
			prev = 0
			continue
		}
		if cur.Len() > 0 && unicode.IsUpper(r) && unicode.IsLower(prev) {
			flush()
		}
		cur.WriteRune(unicode.ToLower(r))
		prev = r
	}
	flush()
	return words
}

func projectPrefixRune(r rune) rune {
	if r > unicode.MaxASCII {
		return -1
	}
	r = unicode.ToLower(r)
	if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
		return r
	}
	return -1
}

func normalizeProjectPrefix(raw, fallbackName string) string {
	cleaned := strings.Map(projectPrefixRune, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-_")
	if cleaned != "" {
		if len(cleaned) > 8 {
			return cleaned[:8]
		}
		return cleaned
	}
	if suggested := suggestProjectPrefix(fallbackName); suggested != "" {
		return suggested
	}
	return "proj"
}

func sanitizeProjectSlug(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '.':
			return r
		case ' ', '/', '\\':
			return '-'
		}
		return projectPrefixRune(r)
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-_.")
	for strings.Contains(cleaned, "..") {
		cleaned = strings.ReplaceAll(cleaned, "..", ".")
	}
	for strings.Contains(cleaned, "--") {
		cleaned = strings.ReplaceAll(cleaned, "--", "-")
	}
	return strings.Trim(cleaned, "-_.")
}

func hasSensitiveGitQuery(q string) bool {
	if q == "" {
		return false
	}
	lower := strings.ToLower(q)
	for _, kw := range []string{"token", "secret", "password", "auth", "key"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isValidGitHostname(host string) bool {
	if host == "" || strings.HasPrefix(host, "-") || strings.HasSuffix(host, "-") ||
		strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return false
	}
	labels := strings.Split(host, ".")
	for _, lbl := range labels {
		if lbl == "" || strings.HasPrefix(lbl, "-") || strings.HasSuffix(lbl, "-") {
			return false
		}
		for i := 0; i < len(lbl); i++ {
			c := lbl[i]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

func parseGitPort(raw string) (string, bool) {
	if raw == "" || len(raw) > 5 {
		return "", false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return "", false
		}
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > 65535 {
		return "", false
	}
	return strconv.Itoa(v), true
}

// parseCanonicalGitRemote validates and normalizes HTTPS, HTTP, SSH, Git, and
// SCP-style repository URLs into a canonical "<host>[:<port>]/<path>" identity
// and trailing repository slug.
func parseCanonicalGitRemote(raw string) (canonicalID, repoSlug string, ok bool) {
	if raw == "" {
		return "", "", false
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || r < 0x20 || r == 0x7f || r == '\\' {
			return "", "", false
		}
	}
	if strings.HasPrefix(strings.ToLower(raw), "ext::") {
		return "", "", false
	}

	var scheme, host, port, rawPathAndQuery string
	if idx := strings.Index(raw, "://"); idx >= 0 {
		scheme = strings.ToLower(raw[:idx])
		switch scheme {
		case "https", "http", "ssh", "git":
		default:
			return "", "", false
		}
		rest := raw[idx+3:]
		slashIdx := strings.IndexByte(rest, '/')
		if slashIdx <= 0 {
			return "", "", false
		}
		authority := rest[:slashIdx]
		rawPathAndQuery = rest[slashIdx+1:]
		if strings.ContainsAny(authority, "?#") {
			return "", "", false
		}

		hostport := authority
		if at := strings.LastIndexByte(authority, '@'); at >= 0 {
			userinfo := authority[:at]
			hostport = authority[at+1:]
			if userinfo == "" || strings.HasPrefix(userinfo, "-") || strings.Contains(userinfo, ":") {
				return "", "", false
			}
		}
		if hostport == "" {
			return "", "", false
		}
		if colon := strings.LastIndexByte(hostport, ':'); colon >= 0 {
			host = hostport[:colon]
			var validPort bool
			port, validPort = parseGitPort(hostport[colon+1:])
			if !validPort {
				return "", "", false
			}
		} else {
			host = hostport
		}
		if !isValidGitHostname(host) {
			return "", "", false
		}
		host = strings.ToLower(host)
		if host == "www.github.com" {
			host = "github.com"
		}
		if host == "ssh.github.com" && port == "443" {
			host = "github.com"
			port = ""
		}
		switch scheme {
		case "https":
			if port == "443" {
				port = ""
			}
		case "http":
			if port == "80" {
				port = ""
			}
		case "ssh":
			if port == "22" {
				port = ""
			}
		case "git":
			if port == "9418" {
				port = ""
			}
		}
	} else {
		// SCP-style remote: user@host:owner/repo[.git]
		colonIdx := strings.IndexByte(raw, ':')
		if colonIdx <= 0 {
			return "", "", false
		}
		left := raw[:colonIdx]
		rawPathAndQuery = raw[colonIdx+1:]
		if strings.ContainsAny(left, "/?#") {
			return "", "", false
		}
		at := strings.LastIndexByte(left, '@')
		if at <= 0 {
			return "", "", false
		}
		user := left[:at]
		host = left[at+1:]
		if user == "" || strings.HasPrefix(user, "-") || strings.Contains(user, ":") {
			return "", "", false
		}
		if !isValidGitHostname(host) {
			return "", "", false
		}
		host = strings.ToLower(host)
		if host == "www.github.com" {
			host = "github.com"
		}
	}

	rawPath := rawPathAndQuery
	if hash := strings.IndexByte(rawPath, '#'); hash >= 0 {
		rawPath = rawPath[:hash]
	}
	if qIdx := strings.IndexByte(rawPath, '?'); qIdx >= 0 {
		if hasSensitiveGitQuery(rawPath[qIdx+1:]) {
			return "", "", false
		}
		rawPath = rawPath[:qIdx]
	}
	if rawPath == "" || strings.Contains(rawPath, ":") {
		return "", "", false
	}
	rawPath = strings.TrimSuffix(rawPath, "/")
	if rawPath == "" {
		return "", "", false
	}

	segs := strings.Split(rawPath, "/")
	if len(segs) < 2 {
		return "", "", false
	}
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			return "", "", false
		}
	}
	last := segs[len(segs)-1]
	if len(last) >= 4 && strings.EqualFold(last[len(last)-4:], ".git") {
		last = last[:len(last)-4]
	}
	if last == "" || last == "." || last == ".." {
		return "", "", false
	}
	segs[len(segs)-1] = last

	if host == "github.com" {
		for i := range segs {
			segs[i] = strings.ToLower(segs[i])
		}
	}
	normPath := strings.Join(segs, "/")
	repoSlug = segs[len(segs)-1]
	hostPart := host
	if port != "" {
		hostPart = host + ":" + port
	}
	return hostPart + "/" + normPath, repoSlug, true
}

func joinNodeWorkspacePath(defaultRoot, name string) string {
	root := strings.TrimSpace(defaultRoot)
	slug := strings.TrimSpace(name)
	if slug == "" {
		slug = "project"
	}
	if root == "" {
		return "~/workspaces/" + slug
	}
	style := pathpicker.PathStylePOSIX
	if hasWindowsDrivePrefix(root) || strings.Contains(root, `\`) {
		style = pathpicker.PathStyleWindows
	}
	return joinNodeStylePath(root, slug, style)
}

// availableNodes classifies online hosts for this project. Single-node
// projects return only their bound node in ready and nil in onDemand; global
// projects split online hosts into materialized (ready) and on-demand clone
// targets.
func (p projectRecord) availableNodes(allNodes []nodeHostInfo) (ready []nodeHostInfo, onDemand []nodeHostInfo) {
	if p.Scope == projectScopeSingleNode {
		pinned := p.PinnedNodeID
		if pinned == "" {
			if b, ok := p.primaryBinding(); ok {
				pinned = b.NodeID
			}
		}
		for _, n := range allNodes {
			if n.ID == pinned && n.Online {
				ready = append(ready, n)
				break
			}
		}
		return ready, nil
	}

	for _, n := range allNodes {
		if !n.Online {
			continue
		}
		if b, ok := p.bindingForNode(n.ID); ok && b.Materialized && strings.TrimSpace(b.Path) != "" {
			ready = append(ready, n)
		} else {
			onDemand = append(onDemand, n)
		}
	}
	return ready, onDemand
}

func formatNodeDelta(ahead, behind int) string {
	switch {
	case ahead > 0 && behind > 0:
		return fmt.Sprintf("+%d/-%d", ahead, behind)
	case ahead > 0:
		return fmt.Sprintf("+%d", ahead)
	case behind > 0:
		return fmt.Sprintf("-%d", behind)
	default:
		return ""
	}
}

func formatNodeDriftDetail(b projectNodeBinding, locale string) string {
	var parts []string
	if b.AheadOfRemote > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("领先远端 %d 个提交（未推送）", b.AheadOfRemote),
			fmt.Sprintf("%d commits ahead of remote (unpushed)", b.AheadOfRemote)))
	}
	if b.BehindRemote > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("落后远端 %d 个提交", b.BehindRemote),
			fmt.Sprintf("%d commits behind remote", b.BehindRemote)))
	}
	if b.DirtyFiles > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("有 %d 处未提交改动", b.DirtyFiles),
			fmt.Sprintf("has %d uncommitted changes", b.DirtyFiles)))
	}
	return strings.Join(parts, " · ")
}

// versionDriftSummary reports whether any materialized node on a Global Git
// project has diverged from remote or carries uncommitted edits, and returns
// only the launch baselines physically reachable from targetNodeID.
func (p projectRecord) versionDriftSummary(targetNodeID, locale string) (hasDrift bool, sources []projectBaselineOption) {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return false, nil
	}

	anyDiverged := false
	defaultBranch := ""
	var targetBinding projectNodeBinding
	targetMat := false
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.NodeID == targetNodeID {
			targetBinding = b
			targetMat = true
			if b.DefaultBranch != "" {
				defaultBranch = b.DefaultBranch
			}
		}
		if defaultBranch == "" && b.DefaultBranch != "" {
			defaultBranch = b.DefaultBranch
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			anyDiverged = true
		}
	}
	if !anyDiverged {
		return false, nil
	}
	if defaultBranch == "" {
		defaultBranch = p.defaultBranchName()
	}

	remoteOpt := projectBaselineOption{
		ID:       "remote",
		Label:    fmt.Sprintf("%s · %s", wbText(locale, "远端", "Remote"), defaultBranch),
		Detail:   wbText(locale, "远端基准 · "+p.RemoteURL, "Remote baseline · "+p.RemoteURL),
		Branch:   defaultBranch,
		IsRemote: true,
	}

	// Only physically reachable baselines on targetNodeID are selectable:
	// 1. Remote baseline (origin/<branch>), always reachable for Global Git projects.
	// 2. targetNodeID's own local branch, only if materialized AND ahead or dirty.
	if targetMat && (targetBinding.AheadOfRemote > 0 || targetBinding.DirtyFiles > 0) {
		branch := targetBinding.DefaultBranch
		if branch == "" {
			branch = defaultBranch
		}
		label := fmt.Sprintf("%s · %s", targetBinding.NodeID, branch)
		if delta := formatNodeDelta(targetBinding.AheadOfRemote, targetBinding.BehindRemote); delta != "" {
			label = fmt.Sprintf("%s · %s (%s)", targetBinding.NodeID, branch, delta)
		} else if targetBinding.DirtyFiles > 0 {
			label = wbText(locale,
				fmt.Sprintf("%s · %s (%d 处未提交)", targetBinding.NodeID, branch, targetBinding.DirtyFiles),
				fmt.Sprintf("%s · %s (%d dirty)", targetBinding.NodeID, branch, targetBinding.DirtyFiles))
		}
		localOpt := projectBaselineOption{
			ID:         "node:" + targetBinding.NodeID,
			Label:      label,
			Detail:     formatNodeDriftDetail(targetBinding, locale),
			NodeID:     targetBinding.NodeID,
			Branch:     branch,
			Ahead:      targetBinding.AheadOfRemote,
			Behind:     targetBinding.BehindRemote,
			DirtyFiles: targetBinding.DirtyFiles,
		}
		if targetBinding.AheadOfRemote > 0 {
			localOpt.Recommended = true
			return true, []projectBaselineOption{localOpt, remoteOpt}
		}
		remoteOpt.Recommended = true
		return true, []projectBaselineOption{remoteOpt, localOpt}
	}

	remoteOpt.Recommended = true
	return true, []projectBaselineOption{remoteOpt}
}

// otherOnlineAheadNodes returns materialized nodes other than targetNodeID that
// are online and carry unpushed commits ahead of remote, ordered by commit lead.
func (p projectRecord) otherOnlineAheadNodes(targetNodeID string, nodes []nodeHostInfo) []projectNodeBinding {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return nil
	}
	online := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.Online {
			online[n.ID] = true
		}
	}
	var ahead []projectNodeBinding
	for _, b := range p.Nodes {
		if b.NodeID == targetNodeID || !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 && online[b.NodeID] {
			ahead = append(ahead, b)
		}
	}
	sort.SliceStable(ahead, func(i, j int) bool {
		if ahead[i].AheadOfRemote != ahead[j].AheadOfRemote {
			return ahead[i].AheadOfRemote > ahead[j].AheadOfRemote
		}
		return ahead[i].NodeID < ahead[j].NodeID
	})
	return ahead
}

func formatProjectDriftBannerText(p projectRecord, locale string) string {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return ""
	}
	var divergedParts []string
	var syncedNodes []string
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			detail := formatNodeDriftDetail(b, locale)
			if detail != "" {
				divergedParts = append(divergedParts, fmt.Sprintf("%s %s", b.NodeID, detail))
			}
		} else {
			syncedNodes = append(syncedNodes, b.NodeID)
		}
	}
	if len(divergedParts) == 0 {
		return ""
	}
	body := strings.Join(divergedParts, wbText(locale, "；", "; "))
	if len(syncedNodes) > 0 {
		syncedList := strings.Join(syncedNodes, " / ")
		body += wbText(locale,
			fmt.Sprintf("；%s 与远端齐平", syncedList),
			fmt.Sprintf("; %s match remote", syncedList))
	}
	return wbText(locale, "跨节点版本差：", "Version drift: ") + body
}
