package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: data-validator <data-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	total := 0
	valid := 0
	invalid := 0
	var errs []string
	for scanner.Scan() {
		line := scanner.Text()
		total++
		parts := strings.Split(line, ",")
		ok := true
		if len(parts) < 2 {
			errs = append(errs, fmt.Sprintf("Row %d: too few columns", total))
			ok = false
		}
		for _, p := range parts {
			if strings.TrimSpace(p) == "" {
				errs = append(errs, fmt.Sprintf("Row %d: empty field", total))
				ok = false
			}
		}
		if ok {
			valid++
		} else {
			invalid++
		}
	}
	fmt.Println("Data Validation Report")
	fmt.Println("======================")
	fmt.Printf("Total rows:  %d\n", total)
	fmt.Printf("Valid:       %d\n", valid)
	fmt.Printf("Invalid:     %d\n", invalid)
	if total > 0 {
		fmt.Printf("Quality:     %.1f%%\n", float64(valid)/float64(total)*100)
	}
	if len(errs) > 0 {
		fmt.Println("\nErrors:")
		for _, e := range errs[:min(len(errs), 5)] {
			fmt.Printf("  - %s\n", e)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}