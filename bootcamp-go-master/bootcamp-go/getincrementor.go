package bootcamp

func GetIncrementor(start int, step int) func() int {
	Func := func() int {
		start += step
		return start
	}
	return Func
}
