package list

func (l *List) ForEach(fn func(n *ListNode)) {
	for a := l.Head; a != nil; a = a.Next {
		fn(a)
	}
}
