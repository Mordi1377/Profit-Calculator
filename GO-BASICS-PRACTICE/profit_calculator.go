package main

import "fmt"

func main() {
	var revenu float64 
	var expenses float64
	var taxRate float64

	fmt.Print("Revenu: ")
	fmt.Scan(&revenu)

	fmt.Print("Expenses: ")
	fmt.Scan(&expenses)

	fmt.Print("Tax Rate: ")
	fmt.Scan(&taxRate)

	ebt := revenu - expenses
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit

	fmt.Println(ebt)
	fmt.Println(profit)
	fmt.Println(ratio)
}