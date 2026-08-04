package bootcamp

func GetMathOperation(op string) *func(int, int) int {
	switch op {
	case "add":
		add := func(a, b int) int {
			return a + b
		}
		return &add
	case "subtract":
		subtract := func(a, b int) int {
			return a - b
		}
		return &subtract
	case "multiply":
		multiply := func(a, b int) int {
			return a * b
		}
		return &multiply
	case "divide":
		divide := func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a / b
		}
		return &divide
	default:
		return nil
	}
}
