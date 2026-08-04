package bootcamp

func RotateWords(s string) string {
	n := len(s)
	var words []string
	var spaces []string
	var currentword []byte
	var currentspaces []byte

	for i := 0; i < n; i++ {
		if s[i] == ' ' {
			if len(currentword) > 0 {
				words = append(words, string(currentword))
				currentword = []byte{}
			}
			currentspaces = append(currentspaces, s[i])
		} else {
			if len(currentspaces) > 0 {
				spaces = append(spaces, string(currentspaces))
				currentspaces = []byte{}
			}
			currentword = append(currentword, s[i])
		}
	}
	if len(currentword) > 0 {
		words = append(words, string(currentword))
	}
	if len(currentspaces) > 0 {
		spaces = append(spaces, string(currentspaces))
	}

	if len(words) > 1 {
		lastword := words[len(words)-1]
		copy(words[1:], words[:len(words)-1])
		words[0] = lastword
	}

	result := ""
	wordindex := 0
	spaceindex := 0

	for wordindex < len(words) || spaceindex < len(spaces) {
		if wordindex < len(words) {
			result += words[wordindex]
			wordindex++
		}
		if spaceindex < len(spaces) {
			result += spaces[spaceindex]
			spaceindex++
		}
	}

	return result
}
