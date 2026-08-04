package list

func (l *List) Find(fn func(v interface{}) bool) *ListNode {
	for i := l.Head; i.Next != nil; i = i.Next {
		if fn(i.Value) {
			return i
		}
	}

	return nil
}
