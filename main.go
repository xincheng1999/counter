package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("./word.txt") //data is a byte slice

	wordCount := CountWords(data)
	fmt.Println("Word count:", wordCount)
}

func CountWords(data []byte) int {
	words := bytes.Fields(data)
	return len(words)

	// wordCount := 0
	// wasSpace := true
	// for _, x := range data {
	// 	isSpace := (x == ' ' || x == '\n' || x == '\t')
	// 	if wasSpace && !isSpace {
	// 		wordCount++
	// 	}
	// 	wasSpace = isSpace
	// }

	// return wordCount

	// if len(data) == 0 {
	// 	return 0
	// }

	// wordCount := 0
	// for _, x := range data { //range return two values: index and value
	// 	if x == ' ' {
	// 		wordCount++
	// 	}
	// }
	// return wordCount + 1
}
