package main

import (
	"io"
)

type CSVParser interface {
	ReadLine(r io.Reader) (string, error)
	GetField(n int) (string, error)
	GetNumberOfFields() int
}

// Mine custom error type
type CSVError string

func (e CSVError) Error() string {
	return string(e)
}

// Error definitions without using the errors package
var (
	ErrQuote      = CSVError("Excess or missing \" in quoted-field")
	ErrFieldCount = CSVError("Wrong number of fields")
)

// CSVReader implements the CSVParser interface
type CSVReader struct {
	CurrentFields []string
	delimiter     rune
	buffer        []byte // Buffer for reading
	InQuotes      bool   // Tracks whether we are inside quotes
}

// NewCSVReader creates a new CSVReader with the specified delimiter
func NewCSVReader(delimiter rune) *CSVReader {
	return &CSVReader{
		delimiter: delimiter,
		buffer:    make([]byte, 0),
	}
}

// ReadLine reads a line from CSV, supporting multiline fields
func (c *CSVReader) ReadLine(r io.Reader) (string, error) {
	var line []byte
	var PrevChar byte

	for {
		b, err := c.ReadByte(r)
		if err != nil {
			if len(line) > 0 && err == io.EOF {
				break
			}
			return "", err
		}

		if !c.InQuotes {
			if b == '\n' {
				if PrevChar == '\r' {

					PrevChar = 0
					continue
				}
				break
			} else if b == '\r' {
				PrevChar = b
				continue
			}
		}

		line = append(line, b)
		PrevChar = b

		if b == '"' {
			c.InQuotes = !c.InQuotes
		}
	}

	// Check for unbalanced quotes
	if c.InQuotes {
		return "", ErrQuote
	}

	c.CurrentFields = c.SplitFields(string(line))

	return string(line), nil
}

// Returns the number of fields from the last read line
func (c *CSVReader) GetNumberOfFields() int {
	return len(c.CurrentFields)
}

// Returns the nth field from the last read line
func (c *CSVReader) GetField(n int) (string, error) {
	if n < 0 || n >= len(c.CurrentFields) {
		return "", ErrFieldCount
	}
	return c.CurrentFields[n], nil
}

// Reads one byte from io.Reader using an internal buffer
func (c *CSVReader) ReadByte(r io.Reader) (byte, error) {
	if len(c.buffer) == 0 {
		buf := make([]byte, 1024)
		n, err := r.Read(buf)
		if err != nil {
			return 0, err
		}
		c.buffer = buf[:n]
	}

	b := c.buffer[0]
	c.buffer = c.buffer[1:]
	return b, nil
}

// Splits a line into fields, trimming spaces
func (c *CSVReader) SplitFields(line string) []string {
	var fields []string
	var field []rune
	InQuotes := false // Локальная переменная для отслеживания кавычек
	i := 0
	LineRunes := []rune(line)

	for i < len(LineRunes) {
		char := LineRunes[i]

		switch char {
		case '"':
			if InQuotes {
				if i+1 < len(LineRunes) && LineRunes[i+1] == '"' {
					// Экранированная кавычка
					field = append(field, '"')
					i += 2
				} else {
					// Закрывающая кавычка
					InQuotes = false
					i++
				}
			} else {

				InQuotes = true
				i++
			}
		case c.delimiter:
			if InQuotes {
				field = append(field, char)
			} else {

				TrimmedField := TrimSpace(string(field))
				fields = append(fields, TrimmedField)
				field = []rune{}
			}
			i++
		case '\n', '\r':
			if InQuotes {
				field = append(field, char)
			}

			i++
		default:
			field = append(field, char)
			i++
		}
	}

	// Добавляем последнее поле
	TrimmedField := TrimSpace(string(field))
	fields = append(fields, TrimmedField)

	return fields
}

// Removes leading and trailing whitespace from a string
func TrimSpace(s string) string {
	var start, end int
	runes := []rune(s)
	length := len(runes)

	// Find the index of the first non-space character
	for start = 0; start < length; start++ {
		if !IsSpace(runes[start]) {
			break
		}
	}

	// If the string is all spaces
	if start == length {
		return ""
	}

	// Find the index of the last non-space character
	for end = length - 1; end >= 0; end-- {
		if !IsSpace(runes[end]) {
			break
		}
	}

	// Return the substring without leading and trailing spaces
	return string(runes[start : end+1])
}

// Checks if a rune is a whitespace character
func IsSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}
