package content

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"creditcard/utils"
)

// Generates a valid card number based on the brand and issuer provided
func IssueCard(brand, issuer, brands, issuers string) (string, error) {
	// Finds the correct file path for the brands/issuers file
	brands = utils.FindFile(brands)
	issuers = utils.FindFile(issuers)

	prefix := WhatPrefix(issuer, issuers)
	if !IsValidBrandForIssuer(brand, prefix, brands) {
		return "", fmt.Errorf("Brand and issuer does not match")
	}
	if prefix == "" {
		return "", fmt.Errorf("Issuer not found")
	}

	var RequiredLength int
	switch brand {
	case "VISA":
		if len(prefix) == 4 {
			RequiredLength = 16
		} else {
			RequiredLength = 13
		}
	case "MASTERCARD":
		RequiredLength = 16

	case "AMEX":
		RequiredLength = 15
	default:
		return "",
			fmt.Errorf("Unsupported brand")
	}
	if len(prefix) >= RequiredLength {
		return "", fmt.Errorf("Can`t generate a valid card number")
	}
	number := prefix + GenerateRandomDigits(RequiredLength-len(prefix)-1)
	number += CalculateCheckDigit(number)

	if !utils.Validate(number) {
		return "", fmt.Errorf("Failed to generate a valid card number")
	}
	return number, nil
}

// Check brand and issuer
func IsValidBrandForIssuer(brand, prefix, brands string) bool {
	file, err := os.Open(brands)
	if err != nil {
		return false
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}
		if strings.HasPrefix(prefix, parts[1]) && parts[0] == brand {
			return true
		}
	}
	return false
}

// Retrieves the prefix for a given issuer from the issuers file
func WhatPrefix(issuer, issuers string) string {
	file, err := os.Open(issuers)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}
		if parts[0] == issuer {
			return parts[1]
		}
	}
	return ""
}

// Generates a string of random digits of the specified length
func GenerateRandomDigits(count int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	digits := ""
	for i := 0; i < count; i++ {
		digits += fmt.Sprintf("%d", r.Intn(10))
	}
	return digits
}

// Calculates the check digit for a card number using the Luhn algorithm
func CalculateCheckDigit(number string) string {
	sum := 0
	double := true
	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	CheckDigit := (10 - (sum % 10)) % 10
	return fmt.Sprintf("%d", CheckDigit)
}
