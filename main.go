package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

type DisplayOptions struct {
	ShowLines bool
	ShowWords bool
	ShowBytes bool
}

func (d DisplayOptions) ShouldShowLines() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowLines
}

func (d DisplayOptions) ShouldShowWords() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowWords
}

func (d DisplayOptions) ShouldShowBytes() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowBytes
}

func main() {
	opts := DisplayOptions{}
	flag.BoolVar(&opts.ShowLines,
		"l",
		false,
		"Used to toggle whether or not to show line count",
	)

	flag.BoolVar(&opts.ShowWords,
		"w",
		false,
		"Used to toggle whether or not to show word count",
	)

	flag.BoolVar(&opts.ShowBytes,
		"c",
		false,
		"Used to toggle whether or not to show byte count",
	)

	flag.Parse()

	fmt.Println(opts)

	log.SetFlags(0)

	totals := Counts{}
	filenames := flag.Args() // get non-flag command-line arguments

	for _, filename := range filenames {
		counts, err := CountFile(filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
			continue
		}
		counts.Print(os.Stdout, opts, filename)
		totals.Add(counts)
	}

	if len(filenames) == 0 {
		// Handle stdin
		GetCounts(os.Stdin).Print(os.Stdout, opts)
	}

	if len(filenames) > 1 {
		totals.Print(os.Stdout, opts, "total")
	}
}
