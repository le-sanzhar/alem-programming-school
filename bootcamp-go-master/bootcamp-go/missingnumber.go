package bootcamp

func MissingNumber(arr []int) int {
	for i := 1; i < 1000; i++ {
		if Compare(i, arr) == false {
			return i
		}
	}
	return 1
}

func Compare(n int, arr []int) bool {
	for i := 0; i < len(arr); i++ {
		if arr[i] == n {
			return true
		}
	}
	return false
}
