package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Открываем CSV файл
	file, err := os.Open("test.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Создаем CSV парсер
	parser := NewCSVReader(',')

	// Чтение строк из CSV файла
	for {
		line, err := parser.ReadLine(file)
		if err == io.EOF {
			break
		}
		if err == ErrQuote {
			fmt.Println("Error reading line:", err)
			fmt.Println("Line:", line)
			continue
		}
		if err != nil {
			fmt.Println("Error reading line:", err)
			return
		}

		fmt.Println("Line:", line)

		// Получаем количество полей в текущей строке
		NumFields := parser.GetNumberOfFields()

		// Выводим все поля
		for i := 0; i < NumFields; i++ {
			field, err := parser.GetField(i)
			if err != nil {
				fmt.Println("Error getting field:", err)
				continue
			}
			fmt.Printf("Field %d: %s\n", i, field)
		}
	}
}
