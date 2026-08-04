package list

func (l *List) Len() int {
	num := 0
	for e := l.Head; e != nil; e = e.Next {
		num++
	}
	return num
}
