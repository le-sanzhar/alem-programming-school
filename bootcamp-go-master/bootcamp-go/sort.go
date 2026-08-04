package bootcamp

func Sort(arr []int, fn func(int, int) bool) {
	for i := 0; i < len(arr)-1; i++ {
		minindex := i
		for j := i + 1; j < len(arr); j++ {
			if fn(arr[j], arr[minindex]) {
				minindex = j
			}
		}

		if minindex != i {
			arr[i], arr[minindex] = arr[minindex], arr[i]
		}
	}
}
