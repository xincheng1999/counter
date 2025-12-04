package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"text/tabwriter"
)

type DisplayOptions struct {
	ShowLines  bool
	ShowWords  bool
	ShowBytes  bool
	ShowHeader bool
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

func (d DisplayOptions) PrintHeader(w io.Writer) {
	temp := []string{}
	if d.ShouldShowLines() {
		temp = append(temp, "Lines")
	}
	if d.ShouldShowWords() {
		temp = append(temp, "Words")
	}
	if d.ShouldShowBytes() {
		temp = append(temp, "Bytes")
	}

	line := strings.Join(temp, "\t") + "\t"
	fmt.Fprintln(w, line)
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

	flag.BoolVar(&opts.ShowHeader,
		"header",
		false,
		"Used to toggle whether or not to show column headers",
	)

	flag.Parse() // parse command-line flags

	log.SetFlags(0)

	wr := tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', tabwriter.AlignRight)

	totals := Counts{}
	filenames := flag.Args() // get non-flag command-line arguments
	didError := false

	if opts.ShowHeader {
		opts.PrintHeader(wr)
	}

	for _, filename := range filenames {
		counts, err := CountFile(filename)
		if err != nil {
			didError = true
			fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
			continue
		}
		counts.Print(wr, opts, filename)
		totals.Add(counts)
	}

	if len(filenames) == 0 {
		// Handle stdin
		GetCounts(os.Stdin).Print(wr, opts)
	}

	if len(filenames) > 1 {
		totals.Print(wr, opts, "total")
	}

	wr.Flush()

	if didError {
		os.Exit(1) // exit with status code 1 if there was any error
	}

}
