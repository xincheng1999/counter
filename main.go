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
		counts, err := CountFile(filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
			continue
		}
		fmt.Println(counts.Lines, counts.Words, counts.Bytes, filename)
		total += counts.Words
	}

	if len(filenames) == 0 {
		// Handle stdin
		counts := GetCounts(os.Stdin)
		fmt.Println(counts.Lines, counts.Words, counts.Bytes, "")
	}

	if len(filenames) > 1 {
		fmt.Println(total, "total")
	}
}
