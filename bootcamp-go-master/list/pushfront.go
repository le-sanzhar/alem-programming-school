package list

func (l *List) PushFront(v interface{}) {
	newNode := &ListNode{
		Value: v,
		Next:  l.Head,
	}
	if l.Head == nil {
		l.Tail = newNode
	}
	l.Head = newNode
}
