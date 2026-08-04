package bootcamp

func TextToMorse(s string) string {
	m := map[string]string{
		"A": ".-", "B": "-...", "C": "-.-.", "D": "-..", "E": ".", "F": "..-.", "G": "--.", "H": "....",
		"I": "..",
		"J": ".---",
		"K": "-.-",
		"L": ".-..",
		"M": "--",
		"N": "-.",
		"O": "---",
		"P": ".--.",
		"Q": "--.-",
		"R": ".-.",
		"S": "...",
		"T": "-",
		"U": "..-",
		"V": "...-",
		"W": ".--",
		"X": "-..-",
		"Y": "-.--",
		"Z": "--..",
		"1": ".----",
		"2": "..---",
		"3": "...--",
		"4": "....-",
		"5": ".....",
		"6": "-....",
		"7": "--...",
		"8": "---..",
		"9": "----.",
		"0": "-----",
		".": ".-.-.-",
		",": "--..--",
		"?": "..--..",
	}
	word := ""
	s = Uppercase(s)
	for i, r := range s {
		word += string(m[string(r)])
		if r != ' ' {
			if i != len(s)-1 {
				word += " "
			}
		}

	}
	return word
}

func Uppercase(s string) string {
	var U string
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r = r - 32
			U += string(r)

		} else {
			U += string(r)
		}
	}
	return U
}
