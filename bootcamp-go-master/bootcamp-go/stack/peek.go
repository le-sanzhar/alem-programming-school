package stack

func (s *Stack) Peek() interface{} {
	stackLength := s.Len()
	if stackLength > 0 {
		return s.Value[stackLength-1]
	}
	return nil
}
