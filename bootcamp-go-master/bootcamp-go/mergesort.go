package bootcamp

func MergeSort(arr []int) {
	for i := 0; i < len(arr); i++ {
		for k := i + 1; k < len(arr); k++ {
			if arr[i] > arr[k] {
				arr[i], arr[k] = arr[k], arr[i]
			}
		}
	}
}
