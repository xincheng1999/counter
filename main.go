package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)

	totals := Counts{}
	filenames := os.Args[1:]

	for _, filename := range filenames {
		counts, err := CountFile(filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
			continue
		}
		counts.Print(os.Stdout, filename)
		totals.Add(counts)
	}

	if len(filenames) == 0 {
		// Handle stdin
		GetCounts(os.Stdin).Print(os.Stdout)
	}

	if len(filenames) > 1 {
		totals.Print(os.Stdout, "total")
	}
}
