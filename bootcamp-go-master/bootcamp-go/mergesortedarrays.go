package bootcamp

func MergeSortedArrays(arr1, arr2 []int) []int {
	arr := append(arr1, arr2...)
	for i := 0; i < len(arr); i++ {
		for j := i; j < len(arr); j++ {
			if arr[i] > arr[j] {
				temp := arr[i]
				arr[i] = arr[j]
				arr[j] = temp
			}
		}
	}
	return arr
}
