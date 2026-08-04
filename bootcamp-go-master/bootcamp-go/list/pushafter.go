package list

func (l *List) PushAfter(n *ListNode, v interface{}) {
	newNode := &ListNode{Value: v, Next: n.Next}
	n.Next = newNode
	if l.Tail == n {
		l.Tail = newNode
	}
}
