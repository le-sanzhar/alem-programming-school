package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"creditcard/content"
)

func main() {
	// Initializing a subcommand
	ValidateCmd := flag.NewFlagSet("validate", flag.ExitOnError)
	GenerateCmd := flag.NewFlagSet("generate", flag.ExitOnError)
	InfoCmd := flag.NewFlagSet("information", flag.ExitOnError)
	IssueCmd := flag.NewFlagSet("issue", flag.ExitOnError)

	// Adds a flags "--stdin"
	StdinFlagValidate := ValidateCmd.Bool("stdin", false, "Input from stdin")
	StdinFlagGenerate := GenerateCmd.Bool("stdin", false, "Input from stdin")
	StdinFlagInfo := InfoCmd.Bool("stdin", false, "Input from stdin")

	// Adds flags "--brands" and "--issuers" for the "information" command
	BrandsFile := InfoCmd.String("brands", "", "Path to brands file (required)")
	IssuersFile := InfoCmd.String("issuers", "", "Path to issuers file (required)")
	IssueCmd.StringVar(BrandsFile, "brands", "", "Path to brands file (required)")
	IssueCmd.StringVar(IssuersFile, "issuers", "", "Path to issuers file (required)")

	// Adds flags "--pick" for the "generate" command
	PickFlag := GenerateCmd.Bool("pick", false, "Randomly pick one number")

	// Adds flags "--brands" and "--issuers" for the "issue" command
	BrandFlag := IssueCmd.String("brand", "", "Brand of the card")
	IssuerFlag := IssueCmd.String("issuer", "", "Issuer of the card")

	flag.Parse()

	// Checks for the presence of a subcommand
	if len(os.Args) < 2 {
		fmt.Println("Expected 'validate', 'generate', 'information', or 'issue' subcommands")
		os.Exit(1)
	}

	// Processes the subcommand depending on the 1st argument
	switch os.Args[1] {
	case "validate":
		ValidateCmd.Parse(os.Args[2:])
		numbers := GetInputNumbers(ValidateCmd.Args(), *StdinFlagValidate)
		if len(numbers) == 0 {
			fmt.Println("The card number has not been entered")
			os.Exit(1)
		}
		content.ValidateCmd(numbers)
	case "generate":
		GenerateCmd.Parse(os.Args[2:])
		numbers := GetInputNumbers(GenerateCmd.Args(), *StdinFlagGenerate)
		if len(numbers) == 0 {
			fmt.Println("The pattern has not been entered")
			os.Exit(1)
		}
		content.GenerateCardNumbers(numbers, *PickFlag)
	case "information":
		InfoCmd.Parse(os.Args[2:])
		if *BrandsFile == "" || *IssuersFile == "" {
			fmt.Println("brands.txt or/and issuers.txt must be specified")
			os.Exit(1)
		}
		numbers := GetInputNumbers(InfoCmd.Args(), *StdinFlagInfo)
		if len(numbers) == 0 {
			fmt.Println("The card number has not been entered")
			os.Exit(1)
		}
		for _, number := range numbers {
			info, err := content.CardInfo(number, *BrandsFile, *IssuersFile)
			if err != nil {
				log.Fatalf("Error getting information for card %s: %v", number, err)
			}
			fmt.Println(info)
		}
	case "issue":
		IssueCmd.Parse(os.Args[2:])
		if *BrandsFile == "" || *IssuersFile == "" {
			fmt.Println("brands.txt or/and issuers.txt must be specified")
			os.Exit(1)
		}
		if *BrandFlag == "" || *IssuerFlag == "" {
			fmt.Println("Brand or/and issuer must be specified")
			os.Exit(1)
		}
		CardNumber, err := content.IssueCard(*BrandFlag, *IssuerFlag, *BrandsFile, *IssuersFile)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(CardNumber)
	default:
		fmt.Println("Expected 'validate', 'generate', 'information', or 'issue' subcommands")
		os.Exit(1)
	}
}

// Check if there is an input
func GetInputNumbers(args []string, stdin bool) []string {
	if stdin {
		var input string
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			input += scanner.Text() + " "
		}
		return strings.Fields(input)
	}
	return args
}
