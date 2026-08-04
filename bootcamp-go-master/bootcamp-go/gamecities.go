package bootcamp

func LowerCase(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

func GameCities(cities []string) []string {
	lowCities := make([]string, len(cities))
	for i := range cities {
		lowCity := make([]byte, len(cities[i]))
		for j := 0; j < len(cities[i]); j++ {
			lowCity[j] = LowerCase(cities[i][j])
		}
		lowCities[i] = string(lowCity)
	}

	m := make(map[string][2]byte)
	for _, city := range lowCities {
		first := city[0]
		last := city[len(city)-1]
		m[city] = [2]byte{first, last}
	}

	var LongestChain []string
	for _, city := range lowCities {
		chain := findLongestChain([]string{city}, m, lowCities)
		if len(chain) > len(LongestChain) {
			LongestChain = chain
		}
	}

	return LongestChain
}

func findLongestChain(current []string, m map[string][2]byte, cities []string) []string {
	lastCity := current[len(current)-1]
	lastLetter := m[lastCity][1]

	var LongestChain []string
	for _, city := range cities {
		if m[city][0] == lastLetter {
			if !Contain(current, city) {
				newChain := append(current, city)
				chain := findLongestChain(newChain, m, cities)
				if len(chain) > len(LongestChain) {
					LongestChain = chain
				}
			}
		}
	}

	if len(LongestChain) == 0 {
		LongestChain = current
	}

	return LongestChain
}

func Contain(chain []string, city string) bool {
	for _, c := range chain {
		if c == city {
			return true
		}
	}
	return false
}
