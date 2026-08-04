package list

func rec(n *ListNode, target *ListNode, fn func(a *ListNode, b *ListNode) int) *ListNode {
	if n == target {
		return target
	}

	target = rec(n.Next, target, fn)
	if fn(n, target) > 0 {
		n.Value, target.Value = target.Value, n.Value
	}

	return n
}

func (l *List) Sort(fn func(a *ListNode, b *ListNode) int) {
	for i := l.Head; i != nil; i = i.Next {
		rec(l.Head, i, fn)
	}
}
