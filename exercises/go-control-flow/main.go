// You can edit this code!
// Click here and start typing.
package main

import "fmt"

func main() {
	accounts := map[string]int64{
		"Alice": 1000,
	}

	withdrawals := []int64{
		300,
		800,
		-200,
		700,
		1,
	}

	successCount := 0
	failureCount := 0

	for _, amount := range withdrawals {
		err := withdraw(accounts, "Alice", amount)
		if err != nil {
			// Go does not use try/catch. Functions return errors, which we
			// check explicitly with if err != nil.
			failureCount++
			continue
		}

		successCount++
	}

	fmt.Printf("Successful withdrawals: %d\n", successCount)
	fmt.Printf("Failed withdrawals: %d\n", failureCount)
	fmt.Printf("Final balance: %d\n", accounts["Alice"])
}

func withdraw(accounts map[string]int64, name string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive: %d", amount)
	}

	balance, exists := accounts[name]
	if !exists {
		return fmt.Errorf("account does not exist: %s", name)
	}

	if amount > balance {
		return fmt.Errorf("insufficient funds: balance=%d, withdrawal=%d", balance, amount)
	}

	accounts[name] = balance - amount
	return nil
}
