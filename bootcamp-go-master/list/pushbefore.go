package list

func (l *List) PushBefore(n *ListNode, v interface{}) {
	if l.Head.Value == n.Value {
		newNode := &ListNode{
			Next:  l.Head,
			Value: v,
		}
		l.Head = newNode
		return
	}

	for e := l.Head; e != nil; e = e.Next {
		if e.Next != nil && e.Next.Value == n.Value {
			newNode := &ListNode{
				Next:  e.Next,
				Value: v,
			}
			e.Next = newNode
			return
		}
	}
}
