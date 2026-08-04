package stack

type Stack struct {
	// Implement the internal structure as you see fit
	Value []interface{}
}

func NewStack() *Stack {
	// Initialize and return a new instance of Stack
	return &Stack{}
}

func (s *Stack) Push(v interface{}) {
	// Add an item to the top of the stack
	s.Value = append(s.Value, v)
}

func (s *Stack) Pop() interface{} {
	// Remove and return the item at the top of the stack
	if len(s.Value) > 0 {
		v := s.Value[len(s.Value)-1]
		s.Value = s.Value[:len(s.Value)-1]
		return v
	}
	return nil
}
