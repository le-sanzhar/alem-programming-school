package bootcamp

func ConvertNbrBase(n int, base string) string {
	if n < 0 || len(base) < 2 {
		return ""
	}

	for i := 0; i < len(base); i++ {
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return ""
			}
		}
	}

	var result []rune
	baseLen := len(base)

	for n > 0 {
		remainder := n % baseLen
		result = append(result, rune(base[remainder]))
		n /= baseLen
	}

	return reverseRunes(result)
}

func reverseRunes(runes []rune) string {
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
