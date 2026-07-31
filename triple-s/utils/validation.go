package utils

import (
	"encoding/csv"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Regex for validating bucket names (lowercase letters, numbers, hyphens, dots, and no starting/ending hyphens).
var bucketNameRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9-\\.]{1,61}[a-z0-9])?$`)

func ValidateObjectKey(key string) bool {
	switch {
	case len(key) > 1024:
		return false
	case key == "":
		return false
	case regexp.MustCompile(`^[a-zA-Z0-9!\-_.*'()/]+$`).MatchString(key):
		return true
	default:
		return true
	}
}

// ValidateBucketName checks if the bucket name meets all naming requirements.
func ValidateBucketName(name string) bool {
	switch {
	case len(name) < 3 || len(name) > 63:
		return false
	case strings.Contains(name, "..") || strings.Contains(name, ".-") || strings.Contains(name, "-.") || strings.Contains(name, "--") || strings.Contains(name, "%"):
		return false
	case net.ParseIP(name) != nil:
		return false
	case regexp.MustCompile(`^[a-z0-9]([a-z0-9\-\.]{1,61}[a-z0-9])?$`).MatchString(name):
		return true
	default:
		return false
	}
}

// CheckBucketUniqueness verifies that the bucket name is unique within the CSV metadata.
func CheckBucketUniqueness(name, csvPath string) (bool, error) {
	file, err := os.Open(csvPath)
	if err != nil {
		return false, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return false, err
	}

	// Check if name already exists in the CSV records
	for _, record := range records {
		if len(record) > 0 && record[0] == name {
			return false, nil
		}
	}
	return true, nil
}

// EnsureDirExists checks if the specified directory exists, and creates it if not.
func EnsureDirExists(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, os.ModePerm)
	}
	return nil
}

// EnsureFileExists checks if the specified file exists, and creates it if not.
func EnsureFileExists(filePath string) error {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		file, err := os.Create(filePath)
		if err != nil {
			return err
		}
		defer file.Close()
	}
	return nil
}

// isItIP checks if a bucket name resembles an IP address format.
func isItIP(name string) bool {
	parts := strings.Split(name, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 0 || num > 255 {
			return false
		}
		// Ensure no leading zeros in each part (e.g., "01" is invalid)
		if len(part) > 1 && part[0] == '0' {
			return false
		}
	}
	return true
}
