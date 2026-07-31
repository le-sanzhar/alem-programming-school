package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func main() {
	// Command-line flags
	HelpFlag := flag.Bool("help", false, "Show this help message")
	WFlag := flag.Int("w", 100, "Maximum number of words to generate")
	PFlag := flag.String("p", "", "Starting prefix for generation")
	LFlag := flag.Int("l", 2, "Prefix length (number of words)")
	flag.Parse()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Show help message if --help flag is set
	if *HelpFlag {
		PrintHelp()
		return
	}

	// Validate command-line flags
	ValidateFlags(*LFlag, *WFlag)

	// Check for input text from stdin
	if !CheckStdin() {
		fmt.Fprintln(os.Stderr, "Error: no input text")
		os.Exit(1)
	}

	// Read input text
	text := ReadText()
	if len(text) == 0 {
		fmt.Println("Error: no input text")
		os.Exit(1)
	}

	// Set the starting prefix if not provided
	*PFlag = SetPrefix(*PFlag, *LFlag, text)

	// Initialize Markov Chain
	markov := NewMarkovChain(*LFlag)
	markov.CreateChain(text)

	// Check if starting prefix exists in the chain
	if _, exists := markov.chain[*PFlag]; !exists {
		fmt.Println("Error: starting prefix not found in the text")
		os.Exit(1)
	}

	// Generate text based on Markov Chain
	GeneratedText, err := markov.Generate(*PFlag, *WFlag, r)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Output generated text
	fmt.Println(strings.Join(GeneratedText, " "))
}

// Function to print help message
func PrintHelp() {
	fmt.Println("Markov Chain text generator.")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  markovchain [-w <N>] [-p <S>] [-l <N>]")
	fmt.Println("  markovchain --help")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  --help  Show this screen.")
	fmt.Println("  -w N    Number of maximum words")
	fmt.Println("  -p S    Starting prefix")
	fmt.Println("  -l N    Prefix length")
}

// Validate command-line flags
func ValidateFlags(LFlag, WFlag int) {
	if LFlag == 0 || LFlag > 5 {
		fmt.Println("Error: prefix length must be between 1 and 5")
		os.Exit(1)
	}
	if LFlag < 0 {
		fmt.Println("Error: prefix length cannot be negative")
		os.Exit(1)
	}
	if WFlag == 0 || WFlag > 10000 {
		fmt.Println("Error: maximum number of words must be between 1 and 10000")
		os.Exit(1)
	}
	if WFlag < 0 {
		fmt.Println("Error: maximum number of words cannot be negative")
		os.Exit(1)
	}
}

// Set the starting prefix
func SetPrefix(PFlag string, LFlag int, text []string) string {
	if PFlag == "" {
		// Check if the text has enough words to use as prefix
		if len(text) >= LFlag {
			return strings.Join(text[:LFlag], " ") // Use first N words from the text
		} else {
			fmt.Println("Error: not enough text to generate the prefix")
			os.Exit(1)
		}
	}

	// Validate if the provided prefix matches the prefix length
	PrefixWords := strings.Fields(PFlag)
	if len(PrefixWords) != LFlag {
		fmt.Printf("Error: prefix length is %d, but %d words were provided in the prefix\n", LFlag, len(PrefixWords))
		os.Exit(1)
	}

	return PFlag
}
