package list

func (l *List) RemoveIf(fn func(n *ListNode) bool) {
	for i := l.Head; i != nil; i = i.Next {
		if fn(i) {
			l.Remove(i)
		}
	}
}
