package list

func (l *List) PushBackLists(lists ...*List) {
	for _, list := range lists {
		for i := list.Head; i != nil; i = i.Next {
			l.PushBack(i.Value)
		}
	}
}
