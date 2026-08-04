package bootcamp

import (
	"crypto/md5"
)

const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func bytesToHex(data [16]byte) string {
	hexChars := "0123456789abcdef"
	result := make([]byte, 32)
	for i, b := range data {
		result[i*2] = hexChars[b>>4]
		result[i*2+1] = hexChars[b&0x0f]
	}
	return string(result)
}

func computeMD5Hex(s string) string {
	hash := md5.Sum([]byte(s))
	return bytesToHex(hash)
}

func generate(prefix string, length int, targetHash string) (string, bool) {
	if length == 0 {
		if computeMD5Hex(prefix) == targetHash {
			return prefix, true
		}
		return "", false
	}
	for _, char := range charset {
		result, found := generate(prefix+string(char), length-1, targetHash)
		if found {
			return result, true
		}
	}
	return "", false
}

func BruteForceHash(hash string) string {
	if len(hash) != 32 {
		return ""
	}

	for length := 1; length <= 6; length++ {
		result, found := generate("", length, hash)
		if found {
			return result
		}
	}

	return ""
}
