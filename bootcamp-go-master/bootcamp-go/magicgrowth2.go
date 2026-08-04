package bootcamp

func MagicGrowth2() []string {
	var combinations []string
	for i := '0'; i <= '9'; i++ {
		for j := i + 1; j <= '9'; j++ {
			combinations = append(combinations, string(i)+string(j))
		}
	}
	return combinations
}
