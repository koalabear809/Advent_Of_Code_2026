package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// roygbv
// starts at r
func calcDistance(input string) int {
	// roygbv roygbv roygbv
	colors := "roygbv"
	chars := map[string]int {
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
		"v": 6,
	}

	// iterare through each letter
	total := 0;
	pos := 1
	for _, char := range input {
		if !strings.ContainsRune(colors, char) {
			log.Fatalf("Improper letter: %v", string(char))
		}
		
		gotoPos := chars[string(char)]

		if (gotoPos <= pos) {
			// Wraps around
			total += 6 - pos + gotoPos
		} else {
			// move forward
			total += gotoPos - pos	
		}

		pos = gotoPos
	}

	return total
}

func readInput(file string) string {
	input, err := os.ReadFile(file)
	if err != nil {
		log.Fatal("Unable to read file")
	}

	return strings.TrimSpace(string(input))
}

func main() {
	fmt.Println(calcDistance(readInput("input.txt")))
}
