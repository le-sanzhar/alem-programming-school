package content

import (
	"fmt"
	"os"
	"strings"

	"creditcard/utils"
)

// Generating card numbers based on a pattern
func GenerateCardNumbers(patterns []string, pick bool) {
	for _, pattern := range patterns {
		GeneratedNumbers := GenerateCombinations(pattern)
		if len(GeneratedNumbers) == 0 {
			fmt.Fprintln(os.Stderr, "Failed to generate numbers. Please check the pattern.")
			os.Exit(1)
		}
		// Check if the "--pick" flag is set
		if pick {
			fmt.Println(utils.PickRandom(GeneratedNumbers))
		} else {
			for _, num := range GeneratedNumbers {
				fmt.Println(num)
			}
		}
	}
}

// Generation of all card numbers with subsequent validation
func GenerateCombinations(pattern string) []string {
	AsterisksCount := CountTrailingAsterisks(pattern)
	if AsterisksCount == 0 || AsterisksCount > 4 || !IsValidAsterisksPattern(pattern, AsterisksCount) {
		return []string{}
	}
	return utils.IsValidCards(GenerateAllCombinations(pattern, AsterisksCount))
}

// Counts the number of asterisks (*) at the end of the pattern string
func CountTrailingAsterisks(pattern string) int {
	count := 0
	for i := len(pattern) - 1; i >= 0; i-- {
		if pattern[i] == '*' {
			count++
		} else { // If a non-asterisk character is encountered, stops counting
			break
		}
	}
	return count
}

// Checks whether the pattern with the given number of trailing asterisks (*) is valid
func IsValidAsterisksPattern(pattern string, AsterisksCount int) bool {
	if AsterisksCount == 0 {
		return false
	}
	for i := len(pattern) - AsterisksCount; i < len(pattern); i++ {
		if pattern[i] != '*' {
			return false
		}
	}
	return true // If all trailing characters are asterisks, returns true
}

// Generates all possible digit combinations to replace the asterisks in the pattern
func GenerateAllCombinations(pattern string, count int) []string {
	if count == 0 {
		return []string{pattern} // If no asterisks left, return the current pattern as the only combination
	}
	var combinations []string
	for i := 0; i < 10; i++ {
		NewPattern := strings.Replace(pattern, "*", fmt.Sprintf("%d", i), 1)
		combinations = append(combinations, GenerateAllCombinations(NewPattern, count-1)...)
	}
	return combinations
}
