package main

import (
	"fmt"
)

func main() {
	price := 40
	quanity := 2

	totalPrice := calculateBill(price, quanity)
	fmt.Println("Total Price is: ", totalPrice)
}

func calculateBill(price, quanity int) int {
	var totalPrice = price * quanity
	return totalPrice
}

// func main() {
// 	price, quanity := 40, 2
// 	totalPrice := calculateBill(price, quanity)
// 	fmt.Println("total price is:", totalPrice)
// 	fmt.Printf("total price type is: %T\n", totalPrice)
// }
