package bootcamp

func SliceTargetIndexes(arr []int, target int) []int {
	var trgt []int
	for i := 0; i < len(arr); i++ {
		if arr[i] == target {
			trgt = append(trgt, i)
		}
	}
	return trgt
}
