package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("./word.txt")

	wordCount := 0
	for _, x := range data {
		if x == ' ' {
			wordCount++
		}
	}
	fmt.Println("Word count:", wordCount+1)
}
