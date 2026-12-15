package main

import (
	"crypto/sha256"
	"fmt"
)

func main() {
	value := 65
	fmt.Printf(
		"Decimal: %d, Hexadecimal: %x, Binary: %b, Character: %c, Type: %T\n",
		value, value, value, value, value,
	)

	name := "Alice"
	balance := 1250
	message := fmt.Sprintf("%s has %d satoshis", name, balance)
	fmt.Println("Message:", message)

	// []byte converts the string into the bytes that SHA-256 hashes.
	digest := sha256.Sum256([]byte(message))
	fmt.Printf("SHA-256: %x\n", digest)
}
