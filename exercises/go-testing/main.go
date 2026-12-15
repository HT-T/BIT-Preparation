package main

import (
	"fmt"

	"example.com/bit-preparation/go-testing/ledger"
)

func main() {
	l := ledger.NewLedger()

	if err := l.CreateAccount("Alice"); err != nil {
		fmt.Println(err)
		return
	}

	if err := l.Deposit("Alice", 1000); err != nil {
		fmt.Println(err)
		return
	}

	balance, exists := l.GetBalance("Alice")

	fmt.Println(balance, exists)
}
