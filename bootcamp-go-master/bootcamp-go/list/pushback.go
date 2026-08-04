package list

func (l *List) PushBack(v interface{}) {
	newNode := &ListNode{
		Value: v,
		Next:  nil,
	}
	if l.Tail != nil {
		l.Tail.Next = newNode
	} else {
		l.Head = newNode
	}
	l.Tail = newNode
}
