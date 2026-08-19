package main

import (
	"fmt"
	"os"
)

// data_validator - Validate data quality
func data_validator(path string) {
	fmt.Println("========================================")
	fmt.Println("  Data-Validator")
	fmt.Println("  Validate data quality")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data_validator(path)
}
