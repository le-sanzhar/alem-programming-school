package bootcamp

func UniqCombN(characters string, n int) []string {
	if n == 0 {
		return []string{}
	}
	if len(characters) < n || n < 1 {
		return []string{}
	}

	uniqueMap := make(map[rune]bool)
	for _, char := range characters {
		if uniqueMap[char] {
			return []string{}
		}
		uniqueMap[char] = true
	}

	if n == 1 {
		return splitString(characters)
	}

	var combinations []string
	generateCombinations1(characters, "", n, &combinations)
	return combinations
}

func splitString(s string) []string {
	var result []string
	for _, char := range s {
		result = append(result, string(char))
	}
	return result
}

func generateCombinations1(characters, current string, n int, combinations *[]string) {
	if len(current) == n {
		*combinations = append(*combinations, current)
		return
	}

	for i := 0; i < len(characters); i++ {
		if !contains(current, characters[i:i+1]) {
			generateCombinations1(characters, current+characters[i:i+1], n, combinations)
		}
	}
}

func contains(s, substr string) bool {
	for _, char := range s {
		if string(char) == substr {
			return true
		}
	}
	return false
}
