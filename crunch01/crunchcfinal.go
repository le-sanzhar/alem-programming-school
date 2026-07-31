package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

// Constants for color codes
const (
	Red    = "\033[41m"
	Green  = "\033[42m"
	Yellow = "\033[43m"
	Blue   = "\033[44m"
	White  = "\033[47m"
	Reset  = "\033[0m"
)

// Output function prints the given text string character by character
func Output(text string) {
	str := text
	for i := 0; i < len(str); i++ {
		ap.PutRune(rune(str[i]))
	}
}

// AlphabetNotation function sets the column headers with letters
func AlphabetNotation(HOR, W int, Field [][]rune) {
	letter := 'A'
	for j := 0; j < W; j++ {
		if letter <= 'Z' {
			Field[0][j*8+3+1+HOR] = letter
			letter++
		} else {
			break
		}
	}
	if W > 26 {
		DoubleAlphabetNotation(HOR, W, Field)
	}
}

// colorSet function sets the output color based on the given color code
func colorSet(color int) {
	if color == 1 {
		Output(Red)
	} else if color == 2 {
		Output(Green)
	} else if color == 3 {
		Output(Yellow)
	} else if color == 4 {
		Output(Blue)
	} else if color == 5 {
		Output(White)
	}
}

// DoubleAlphabetNotation function sets the column headers with double letters if columns exceed 26
func DoubleAlphabetNotation(HOR, W int, Field [][]rune) {
	FirstLetter := 'A'
	SecondLetter := 'A'
	for i := 26; i < W; i++ {
		if FirstLetter > 'Z' {
			break
		}
		if SecondLetter < 'Z' {
			Field[0][i*8+3+1+HOR+1] = SecondLetter
			Field[0][i*8+3+1+HOR] = FirstLetter
			SecondLetter++
		} else if SecondLetter == 'Z' {
			Field[0][i*8+3+1+HOR+1] = SecondLetter
			Field[0][i*8+3+1+HOR] = FirstLetter
			SecondLetter = 'A'
			FirstLetter++
		}
	}
}

// NumberNotation function sets the row headers with numbers
func NumberNotation(n, i_idx int, field [][]rune) {
	if n < 10 {
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == n {
				field[i_idx][0] = zero
				return
			} else {
				zero++
			}
		}
	}
	temp := n
	inc := 0
	for temp > 0 {
		temp = temp / 10
		inc++
	}
	temp = n
	ten := 10
	for j := 1; j < inc-1; j++ {
		ten = ten * 10
	}
	for j := 0; j < inc; j++ {
		s := temp / ten
		zero := '0'
		for i := 0; i <= 9; i++ {
			if i == s {
				field[i_idx][j] = zero
				break
			} else {
				zero++
			}
		}
		temp = temp - (s * ten)
		ten = ten / 10
	}
}

// ShiftField function initializes the field with spaces for vertical and horizontal shift
func ShiftField(VER, HOR int, Field [][]rune) {
	for i := 0; i < VER; i++ {
		for j := 0; j < HOR; j++ {
			Field[i][j] = ' '
		}
	}
}

// ScanStrings function reads a grid of strings from the user
func ScanStrings(n, m int) [][]rune {
	strings := make([][]rune, n)
	for i := range strings {
		strings[i] = make([]rune, m)
	}

	fmt.Println("Please, enter the strings:")
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			fmt.Scanf("%c", &strings[i][j])
		}
		var newline rune
		fmt.Scanf("%c", &newline)
	}

	return strings
}

// createWall function places wall cells in the field
func createWall(i_idx, j_idx, VER, HOR int, Field [][]rune, characters [3]rune) {
	for i := 0; i < 3; i++ {
		for j := 0; j < 7; j++ {
			Field[i_idx*3+i+1+VER][j_idx*8+j+1+HOR] = characters[0]
		}
	}
}

// createEmpty function places empty cells in the field
func createEmpty(i_idx, j_idx, VER, HOR int, Field [][]rune) {
	for i := 0; i < 2; i++ {
		for j := 0; j < 7; j++ {
			Field[i_idx*3+i+1+VER][j_idx*8+j+1+HOR] = ' '
		}
	}
	i := 2
	for j := 0; j < 7; j++ {
		Field[i_idx*3+i+1+VER][j_idx*8+j+1+HOR] = '_'
	}
}

// createPlayer function places player characters in the field
func createPlayer(i_idx, j_idx, VER, HOR int, Field [][]rune, characters [3]rune) {
	// Calling CreatePlayer in order to create space and then change the middle rune to the correct one
	createEmpty(i_idx, j_idx, VER, HOR, Field)
	Field[i_idx*3+1+1+VER][j_idx*8+3+1+HOR] = characters[1]
}

// createAward function places award characters in the field
func createAward(i_idx, j_idx, VER, HOR int, Field [][]rune, characters [3]rune) {
	createEmpty(i_idx, j_idx, VER, HOR, Field)
	Field[i_idx*3+1+1+VER][j_idx*8+3+1+HOR] = characters[2]
}

// Main function where the program starts
func main() {
	VER := 2  // Defining the vertical offset of the grid for correct alhabetical notation
	var H int // Height of the grid
	var W int // Width of the grid

	Output("Please, type H:\n")
	fmt.Scanf("%d\n", &H)
	Output("Please, type W:\n")
	fmt.Scanf("%d\n", &W)
	HOR := 3 + len(string(W)) // Defiing the horizontal offset of the grid for correct number notation

	// Create the field with specified dimensions
	field := make([][]rune, H*3+1+VER)
	for i := range field {
		field[i] = make([]rune, W*8+1+HOR+4)
	}

	strings := ScanStrings(H, W) // Scan the strings for the grid

	// Ask the user to input characters for different cell types
	Output("Type characters\n")
	characters := [3]rune{}
	fmt.Scanf("%c%c%c\n", &characters[0], &characters[1], &characters[2])

	// Ask the user to choose colors for different cell types
	colors := [4]int{}
	Output("Available colors:\n")
	Output("1.Red\n")
	Output("2.Green\n")
	Output("3.Yellow\n")
	Output("4.Blue\n")
	Output("5.White\n")
	Output("Choose color for empty cells\n")
	fmt.Scanf("%d\n", &colors[0])
	Output("Choose color for walls\n")
	fmt.Scanf("%d\n", &colors[1])
	Output("Choose color for player\n")
	fmt.Scanf("%d\n", &colors[2])
	Output("Choose color for reward\n")
	fmt.Scanf("%d\n", &colors[3])

	// Initialize the field with spaces for vertical and horizontal shift
	ShiftField(VER, HOR, field)
	// Fill the field with initial characters and lines
	FillField(H, W, VER, HOR, field)
	// Draw the top line of the field
	TopLine(H, W, VER, HOR, field)

	// Iterate over each cell in the grid to create walls, empty spaces, player, or award based on the input strings
	for i := 0; i < H; i++ {
		for j := 0; j < W; j++ {
			if strings[i][j] == '0' { // create wall for cells with '0'
				colorSet(colors[1])
				createWall(i, j, VER, HOR, field, characters)
				Output(Reset)
			} else if strings[i][j] == '1' { // create empty cell for cells with '1'
				colorSet(colors[0])
				createEmpty(i, j, VER, HOR, field)
				Output(Reset)
			} else if strings[i][j] == '2' { // create player for cells with '2'
				colorSet(colors[2])
				createPlayer(i, j, VER, HOR, field, characters)
				Output(Reset)
			} else if strings[i][j] == '3' { // create award for cells with '3'
				colorSet(colors[3])
				createAward(i, j, VER, HOR, field, characters)
				Output(Reset)
			}
		}
	}

	// Set the column headers
	AlphabetNotation(HOR, W, field)
	// Set the row headers
	for i := 0; i < H; i++ {
		NumberNotation(i+1, i*3+1+1+VER, field)
	}
	// Print the field to the console
	PrintField(H, W, VER, HOR, field, colors, strings)
}

// TopLine function draws the top border line of the field
func TopLine(H, W, VER, HOR int, Field [][]rune) {
	Width := W*8 + 1
	Field[0+VER][0+HOR] = ' '
	Field[0+VER][W*8+HOR] = ' '
	for i := 1; i < Width-1; i++ {
		Field[0+VER][i+HOR] = '_'
	}
}

// FillField function fills the field with borders and lines
func FillField(H, W, VER, HOR int, Field [][]rune) {
	Height := H*3 + 1 + VER
	Width := W*8 + 1 + HOR
	for i := 0; i < VER; i++ {
		for j := 0; j < Width; j++ {
			Field[i][j] = ' '
		}
	}
	for i := 0; i < Height; i++ {
		for j := 0; j < HOR; j++ {
			Field[i][j] = ' '
		}
	}
	for i := VER; i < Height; i++ {
		for j := HOR; j < Width; j += 8 {
			Field[i][j] = '|'
		}
	}
}

// PrintField function prints the entire field to the console
func PrintField(H, W, VER, HOR int, Field [][]rune, colors [4]int, strings [][]rune) {
	Width := W*8 + 1 + HOR

	// prints the vertical shift
	for i := 0; i < VER+1; i++ {
		for j := 0; j < Width; j++ {
			ap.PutRune(Field[i][j])
		}
		ap.PutRune('\n')
	}

	// Print the rest of the field
	for i := 0; i < H; i++ {
		for k := 0; k < 3; k++ { // Each cell has 3 lines
			for j := 0; j < HOR+1; j++ {
				ap.PutRune(Field[VER+1+i*3+k][j])
			}
			for m := 0; m < W; m++ {
				// Printing the break sequences to change the color of the cells according to the input
				if strings[i][m] == '0' {
					colorSet(colors[1])
				} else if strings[i][m] == '1' {
					colorSet(colors[0])
				} else if strings[i][m] == '2' {
					colorSet(colors[2])
				} else if strings[i][m] == '3' {
					colorSet(colors[3])
				}
				for l := 0; l < 7; l++ {
					ap.PutRune(Field[VER+1+i*3+k][m*8+HOR+1+l])
				}
				Output(Reset)
				ap.PutRune('|')
			}
			ap.PutRune('\n')
		}
	}
}
