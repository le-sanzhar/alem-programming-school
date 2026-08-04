package bootcamp

func NextPrime(n int) int {
	if n <= 1 {
		return 2
	}

	for {
		n++
		if IsPrime(n) {
			return n
		}
	}
}
