package bootcamp

func PaddingStart(s string, totalLength int) string {
	currentLength := len([]rune(s))
	if currentLength >= totalLength {
		return s
	}
	paddingLength := totalLength - currentLength
	padding := make([]rune, paddingLength)
	for i := range padding {
		padding[i] = ' '
	}
	return string(padding) + s
}
