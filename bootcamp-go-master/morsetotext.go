package bootcamp

func MorseToText(s string) string {
	m := map[string]string{
		".-":     "A",
		"-...":   "B",
		"-.-.":   "C",
		"-..":    "D",
		".":      "E",
		"..-.":   "F",
		"--.":    "G",
		"....":   "H",
		"..":     "I",
		".---":   "J",
		"-.-":    "K",
		".-..":   "L",
		"--":     "M",
		"-.":     "N",
		"---":    "O",
		".--.":   "P",
		"--.-":   "Q",
		".-.":    "R",
		"...":    "S",
		"-":      "T",
		"..-":    "U",
		"...-":   "V",
		".--":    "W",
		"-..-":   "X",
		"-.--":   "Y",
		"--..":   "Z",
		".----":  "1",
		"..---":  "2",
		"...--":  "3",
		"....-":  "4",
		".....":  "5",
		"-....":  "6",
		"--...":  "7",
		"---..":  "8",
		"----.":  "9",
		"-----":  "0",
		".-.-.-": ".",
		"--..--": ",",
		"..--..": "?",
	}
	var text string
	word := ""
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			word += string(s[i])
		} else {
			if i+2 < len(s) && s[i+1] == ' ' && s[i+2] == ' ' {
				if value, ok := m[word]; ok {
					text += value
				}
				text += " "
				word = ""
				i += 2
			} else {
				if value, ok := m[word]; ok {
					text += value
				}
				word = ""
			}
		}
	}

	if value, ok := m[word]; ok {
		text += value
	}

	return text
}
