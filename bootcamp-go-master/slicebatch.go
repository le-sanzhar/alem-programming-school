package bootcamp

func SliceBatch(slice []int, size int) [][]int {
	if size == 0 || size < 0 {
		return nil
	}
	var batch [][]int
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		batch = append(batch, slice[i:end])
	}
	return batch
}
