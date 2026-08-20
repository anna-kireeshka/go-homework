package main

import "fmt"

func main() {
	const USDToEUR float64 = 1.17
	const USDToRUB float64 = 83.20

	const EURToRUB = USDToEUR * USDToRUB

	fmt.Println("Курс евро к рублю =", EURToRUB)
}
