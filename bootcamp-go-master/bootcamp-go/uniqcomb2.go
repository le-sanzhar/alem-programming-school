package bootcamp

func UniqComb2(characters string) []string {
	if len(characters) < 2 || !areCharactersUnique(characters) {
		return []string{}
	}

	var combinations []string

	for i := 0; i < len(characters); i++ {
		for j := 0; j < len(characters); j++ {
			if i != j {
				combinations = append(combinations, string(characters[i])+string(characters[j]))
			}
		}
	}

	return combinations
}

func areCharactersUnique(str string) bool {
	seen := make(map[rune]struct{})
	for _, char := range str {
		if _, ok := seen[char]; ok {
			return false
		}
		seen[char] = struct{}{}
	}
	return true
}
