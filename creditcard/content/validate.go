package content

import (
	"fmt"
	"os"

	"creditcard/utils"
)

// Checks the validity of credit card numbers provided as a slice
func ValidateCmd(numbers []string) {
	for _, number := range numbers {
		if utils.Validate(number) {
			fmt.Println("OK")
		} else {
			fmt.Fprintln(os.Stderr, "INCORRECT")
			os.Exit(1)
		}
	}
}
