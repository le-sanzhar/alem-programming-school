package bootcamp

func Contains(str string, substr string) bool {
	StrLen := len(str)
	SubStrLen := len(substr)
	if SubStrLen == 0 {
		return true
	}
	if StrLen < SubStrLen {
		return false
	}
	for i := 0; i <= StrLen-SubStrLen; i++ {
		if str[i:i+SubStrLen] == substr {
			return true
		}
	}
	return false
}
