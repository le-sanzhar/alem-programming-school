package bootcamp

func MagicGrowthN(n int) []string {
	if n < 1 || n > 10 {
		return []string{}
	}

	var combinations []string
	generateCombinations(n, '0', "", &combinations)
	return combinations
}

func generateCombinations(n int, startRune rune, currentCombination string, combinations *[]string) {
	if n == 0 {
		*combinations = append(*combinations, currentCombination)
		return
	}

	for r := startRune; r <= '9'; r++ {
		generateCombinations(n-1, r+1, currentCombination+string(r), combinations)
	}
}
