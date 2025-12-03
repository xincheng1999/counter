package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)

	total := 0
	filenames := os.Args[1:]

	for _, filename := range filenames {
		wordCount, err := CountWordsInFile(filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
			continue
		}
		fmt.Println(wordCount, filename)
		total += wordCount
	}

	if len(filenames) == 0 {
		// Handle stdin
		wordCount := CountWords(os.Stdin)
		fmt.Println(wordCount)
	}

	if len(filenames) > 1 {
		fmt.Println(total, "total")
	}
}
