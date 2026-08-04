package queue

func (q *Queue) Peek() interface{} {
	if q.Len() > 0 {
		return q.Value[0]
	}

	return nil
}
