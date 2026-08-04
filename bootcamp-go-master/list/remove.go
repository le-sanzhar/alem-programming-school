package list

func (l *List) Remove(n *ListNode) {
	if l == nil || n == nil {
		return
	}
	if l.Head == n {
		l.Head = l.Head.Next
	}
	a := l.Head

	for a != nil && a != n {
		if a.Next == n {
			a.Next = a.Next.Next
		} else {
			a = a.Next
		}
	}
}
