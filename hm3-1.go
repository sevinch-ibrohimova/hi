package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {

	cardFlag := flag.String("card", "", "Номер банковской карты")
	flag.Parse()

	var input string

	if *cardFlag != "" {
		input = *cardFlag
	} else {
		fmt.Print("Введите номер карты: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input = scanner.Text()
		}
	}
	
	normalized := strings.ReplaceAll(input, " ", "")
	normalized = strings.ReplaceAll(normalized, "-", "")

	isCorrect := len(normalized) == 16
	for _, char := range normalized {
		if char < '0' || char > '9' {
			isCorrect = false
			break
		}
	}

	if !isCorrect {
		fmt.Println("Ошибка: неверный формат карты")
		return
	}

	fmt.Printf("Нормализованный номер: %s\n", normalized)
	fmt.Printf("Длина: %d ✓\n\n", len(normalized))

	masked := fmt.Sprintf("%s **** **** %s", normalized[:4], normalized[12:])
	fmt.Printf("Карта: %s\n", masked)
}
