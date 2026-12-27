package searchmatch

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// multiMatcher is an immutable Aho-Corasick trie. Every distinct folded
// token has one terminal node, even when it occurs repeatedly in the query.
type multiMatcher struct {
	root  matchNode
	count int
}

type matchNode struct {
	next       map[rune]*matchNode
	fail       *matchNode
	output     *matchNode // longest terminal suffix, possibly this node
	id, length int        // token index and rune count at a terminal
}

func compileMulti(fields []string) *multiMatcher {
	m := new(multiMatcher)
	for _, field := range fields {
		n := &m.root
		length := 0
		for _, r := range field {
			r = kernelbase.CanonicalFoldRune(r)
			length++
			if n.next == nil {
				n.next = make(map[rune]*matchNode)
			}
			child := n.next[r]
			if child == nil {
				child = new(matchNode)
				n.next[r] = child
			}
			n = child
		}
		if n.output == nil {
			n.output = n
			n.id, n.length = m.count, length
			m.count++
		}
	}

	// Breadth-first order ensures the failure target's output is ready.
	queue := make([]*matchNode, 1, m.count+1)
	queue[0] = &m.root
	for i := 0; i < len(queue); i++ {
		n := queue[i]
		for r, child := range n.next {
			child.fail = &m.root
			if n.fail != nil {
				child.fail = n.fail.step(r)
			}
			if child.output == nil {
				child.output = child.fail.output
			}
			queue = append(queue, child)
		}
	}
	return m
}

func (n *matchNode) step(folded rune) *matchNode {
	for {
		if next := n.next[folded]; next != nil {
			return next
		}
		if n.fail == nil {
			return n
		}
		n = n.fail
	}
}

func (m *multiMatcher) matchAll(fields []string) bool {
	seen := make([]bool, m.count)
	left := m.count
	for _, field := range fields {
		n := &m.root
		for _, r := range field {
			n = n.step(kernelbase.CanonicalFoldRune(r))
			// A previously seen terminal already accounted for every
			// shorter suffix, so each token is marked at most once.
			for hit := n.output; hit != nil && !seen[hit.id]; hit = hit.fail.output {
				seen[hit.id] = true
				left--
				if left == 0 {
					return true
				}
			}
		}
	}
	return false
}
