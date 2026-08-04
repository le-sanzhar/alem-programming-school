package list

func recursion(n *ListNode, l *List) *ListNode {
	if n.Next == nil {
		l.Head = n
		return n
	}
	recursion(n.Next, l)
	l.PushBack(n.Value)
	return n
}

func (l *List) Reverse() {
	recursion(l.Head, l)
}
