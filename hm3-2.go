package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	flagSender := flag.String("sender", "", "Имя отправителя")
	flagAmount := flag.String("amount", "", "Сумма перевода")
	flag.Parse()

	var sender string
	var amount string

	if *flagSender != "" && *flagAmount != "" {
		sender = *flagSender
		amount = *flagAmount
	} else {
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Print("Введите имя отправителя (латиницей): ")
		if scanner.Scan() {
			sender = scanner.Text()
		}

		fmt.Print("Введите сумму: ")
		if scanner.Scan() {
			amount = scanner.Text()
		}
	}

	sender = strings.ToUpper(sender)

	newAmount := amount
	if len(amount) > 3 {
		i := len(amount) - 3 // индекс, куда нужно вставить пробел
		newAmount = amount[:i] + " " + amount[i:]
	}

	fmt.Println("\nОжидаемый вывод:")
	fmt.Printf("%s сум поступили! \n", newAmount)
	fmt.Printf("%s отправил вам деньги\n", sender)
}
