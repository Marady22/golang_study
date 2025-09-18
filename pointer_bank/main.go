package main

import (
	"fmt"
)

// bankAccount with struct
type bankAccount struct {
	Owner   string
	Balance float64
}

// method pointer receiver to deposit
func (b *bankAccount) Deposit(amount float64) {
	b.Balance += amount
	fmt.Printf("%s deposit %.2f. New Balance: %.2f\n", b.Owner, amount, b.Balance)
}

// method pointer receiver to withdraw money
func (b *bankAccount) Withdraw(amount float64) {
	if amount > b.Balance {
		fmt.Printf("%s tried to withdraw %.2f but has insufficient funds. Balance: %.2f\n",
			b.Owner, amount, b.Balance)
		return
	}
	b.Balance -= amount
	fmt.Printf("%s withdraw %.2f. New Balance: %.2f\n", b.Owner, amount, b.Balance)
}

func main() {
	// create bank account
	account := bankAccount{Owner: "Bob", Balance: 300}

	// Deposit and withdraw
	account.Deposit(50)
	account.Withdraw(10)
	account.Withdraw(150)
}
