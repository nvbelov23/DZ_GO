package main

import "fmt"

func main() {
	const USDRUB float64 = 81.59
	const USDEUR float64 = 0.91
	EURRUB := USDRUB / USDEUR /*константу можно объявлять через const USDEUR = USDRUB / USDEUR */
	fmt.Printf("Курс USD к RUB: 1 USD = %.2f\n", USDRUB)
	fmt.Printf("Курс USD к EUR: 1 USD = %.2f\n", USDEUR)
	fmt.Printf("Курс EUR к RUB: 1 EUR = %.2f\n", EURRUB)

}
func input(currency string) {
	fmt.Println("Введинте данные:")
	fmt.Scan(&currency)
}
func calculation(number float64, currency1 float64, currency2 float64)

