package utils

import (
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Checks if a file exists in the current directory
func FindFile(FileName string) string {
	if _, err := os.Stat(FileName); os.IsNotExist(err) {
		FileName = filepath.Join("data", FileName) // If file doesn't exist, look in the "data" folder
	}
	return FileName
}

// Validate checks if the card number is valid using the Luhn algorithm
func Validate(CardNumber string) bool {
	if len(CardNumber) < 13 || len(CardNumber) > 19 {
		return false
	}
	if IfAllZeros(CardNumber) {
		return false
	}
	sum := 0
	double := false
	for i := len(CardNumber) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(CardNumber[i])) // Convert the current character to an integer
		if err != nil {
			return false
		}
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}

// Filters and returns only valid card numbers from the given slice
func IsValidCards(cards []string) []string {
	var ValidCards []string
	for _, card := range cards {
		if Validate(card) {
			ValidCards = append(ValidCards, card)
		}
	}
	return ValidCards
}

// Selects a random element from the given slice of numbers
func PickRandom(Numbers []string) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return Numbers[r.Intn(len(Numbers))]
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
