package firststruct

func (u User) PasswordReliability() string {
	if u.password == "" {
		return "undefined"
	}

	var length, upper, lower, digit, special int

	for _, char := range u.password {
		switch {
		case char >= 'A' && char <= 'Z':
			upper++
		case char >= 'a' && char <= 'z':
			lower++
		case char >= '0' && char <= '9':
			digit++
		case (char >= '!' && char <= '/') || (char >= ':' && char <= '@') || (char >= '[' && char <= '`') || (char >= '{' && char <= '~'):
			special++
		}
	}

	length = len(u.password)
	CriteriaMet := 0
	if length >= 8 {
		CriteriaMet++
	}
	if upper > 0 {
		CriteriaMet++
	}
	if lower > 0 {
		CriteriaMet++
	}
	if digit > 0 {
		CriteriaMet++
	}
	if special > 0 {
		CriteriaMet++
	}

	switch {
	case CriteriaMet == 5:
		return "strong"
	case CriteriaMet >= 3:
		return "medium"
	default:
		return "easy"
	}
}
