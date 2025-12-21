package main

import (
	"fmt"
	"strings"
)

func main() {
	inputCurrency, quantity, outputCurrency := input()
	output := calculation(inputCurrency, quantity, outputCurrency)
	fmt.Printf("%.2f\n", output)

}

func input() (string, float64, string) {
	var inputCurrency, outputCurrency string
	var quantity float64
	for {
		fmt.Print("Валюта ввода USD/RUB/EUR: ")
		fmt.Scan(&inputCurrency)
		inputCurrency = strings.ToUpper(inputCurrency)
		if inputCurrency == "USD" || inputCurrency == "RUB" || inputCurrency == "EUR" {
			break
		} else {
			fmt.Println("Некорректный ввод, повторите попытку!")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
	}
	for {
		fmt.Print("Количество валюты: ")
		_, err := fmt.Scan(&quantity)
		if quantity >= 0 && err == nil {
			break
		} else {
			fmt.Println("Некорректный ввод, повторите попытку!")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
	}
	for {
		fmt.Println("Валюта вывода (USD/RUB/EUR):")
		fmt.Scan(&outputCurrency)
		outputCurrency = strings.ToUpper(outputCurrency)
		if (outputCurrency == "USD" || outputCurrency == "RUB" || outputCurrency == "EUR") && outputCurrency != inputCurrency {
			break
		}
		if outputCurrency == inputCurrency {
			fmt.Println("Некорректный ввод, валюты не должны совпадать!")
		} else {
			fmt.Println("Некорректный ввод, повторите попытку!")
		}
		var discard string
		fmt.Scanln(&discard)
		continue
	}
	return inputCurrency, quantity, outputCurrency
}

func calculation(inputCurrency string, quantity float64, outputCurrency string) float64 {
	const RUBUSD float64 = 81.59
	const USDEUR float64 = 1.07
	const RUBEUR = RUBUSD * USDEUR
	var result float64
	switch {
	case inputCurrency == "RUB" && outputCurrency == "USD":
		result = quantity / RUBUSD
	case inputCurrency == "RUB" && outputCurrency == "EUR":
		result = quantity / RUBEUR
	case inputCurrency == "EUR" && outputCurrency == "RUB":
		result = quantity * RUBEUR
	case inputCurrency == "EUR" && outputCurrency == "USD":
		result = quantity * USDEUR
	case inputCurrency == "USD" && outputCurrency == "RUB":
		result = quantity * RUBUSD
	case inputCurrency == "USD" && outputCurrency == "EUR":
		result = quantity / USDEUR
	}
	return result
}

// const USDRUB float64 = 81.59
// const USDEUR float64 = 0.91
// EURRUB := USDRUB / USDEUR /*константу можно объявлять через const EURRUB = USDRUB / USDEUR */
// fmt.Printf("Курс USD к RUB: 1 USD = %.2f\n", USDRUB)
// fmt.Printf("Курс USD к EUR: 1 USD = %.2f\n", USDEUR)
// fmt.Printf("Курс EUR к RUB: 1 EUR = %.2f\n", EURRUB)
