package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("./word.txt") //data is a byte slice

	wordCount := CountWords(data)
	fmt.Println("Word count:", wordCount)
}

func CountWords(data []byte) int {
	if len(data) == 0 {
		return 0
	}

	wordCount := 0
	for _, x := range data { //range return two values: index and value
		if x == ' ' {
			wordCount++
		}
	}
	return wordCount + 1
}
