package bootcamp

func CountSubstr(s string, substr string) int {
	if substr == "" {
		return 0
	}
	count := 0
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			count++
		}
	}
	return count
}
