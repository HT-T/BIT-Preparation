package main

import (
	"fmt"
	"sort"
)

func main() {
	accounts := map[string]int{
		"Alice":   1000,
		"Bob":     2000,
		"Charlie": 0,
	}

	// Update existing accounts.
	accounts["Alice"] += 500
	accounts["Bob"] -= 300

	// Assigning to a new key creates David's account.
	accounts["David"] = 750

	// The second value from a map lookup tells us whether the key exists.
	_, charlieExists := accounts["Charlie"]
	_, eveExists := accounts["Eve"]

	fmt.Printf("Charlie exists: %t\n", charlieExists)
	fmt.Printf("Eve exists: %t\n", eveExists)

	// Map iteration order is not guaranteed, so sort the names first to make
	// the output stable every time the program runs.
	names := make([]string, 0, len(accounts))
	for name := range accounts {
		names = append(names, name)
	}
	sort.Strings(names)

	total := 0
	for _, name := range names {
		balance := accounts[name]
		fmt.Printf("%s: %d satoshis\n", name, balance)
		total += balance
	}

	fmt.Printf("Total: %d satoshis\n", total)
}
