package content

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"creditcard/utils"
)

// Returns a formatted string with the card's information
func CardInfo(CardNumber, brands, issuers string) (string, error) {
	brands = utils.FindFile(brands)
	issuers = utils.FindFile(issuers)
	IsValid := utils.Validate(CardNumber)
	brand := WhatBrand(CardNumber, brands)
	issuer := WhatIssuer(CardNumber, issuers)
	if IfAllZeros(CardNumber) {
		return fmt.Sprintf("%s\nCorrect: no\nCard Brand: -\nCard Issuer: -", CardNumber), nil
	}
	if strings.TrimSpace(CardNumber) == "" {
		return fmt.Sprintf("%s\nCorrect: no\nCard Brand: -\nCard Issuer: -", CardNumber), nil
	}

	var validity string
	if IsValid {
		validity = "yes"
	} else {
		validity = "no"
		brand = "-"
		issuer = "-"
	}

	return fmt.Sprintf("%s\nCorrect: %s\nCard Brand: %s\nCard Issuer: %s", CardNumber, validity, brand, issuer), nil
}

// Avoid zeros
func IfAllZeros(CardNumber string) bool {
	for _, digit := range CardNumber {
		if digit != '0' {
			return false
		}
	}
	return true
}

// Reads the brand data from the provided file and matches the card number prefix
func WhatBrand(CardNumber, brands string) string {
	file, err := os.Open(brands)
	if err != nil {
		return "-"
	}
	defer file.Close()

	scanner := bufio.NewScanner(file) // Creates a new scanner to read the file line by line
	for scanner.Scan() {
		line := scanner.Text() // Reads the current line from the file
		parts := strings.Split(line, ":")
		if len(parts) != 2 { // // If the line does not contain exactly two parts, skip it
			continue
		}
		if strings.HasPrefix(CardNumber, parts[1]) {
			return parts[0] // If the card number matches the prefix, return the brand name
		}
	}

	if err := scanner.Err(); err != nil {
		return "-"
	}

	return "-"
}

// Reads the issuer data from the provided file and matches the card number prefix
func WhatIssuer(CardNumber, issuers string) string {
	file, err := os.Open(issuers)
	if err != nil {
		return "-"
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}
		if strings.HasPrefix(CardNumber, parts[1]) {
			return parts[0]
		}
	}

	if err := scanner.Err(); err != nil {
		return "-"
	}

	return "-"
}
