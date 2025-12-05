package main

// 将主代码放在专门的cmd目录下，将共享代码放在项目根目录下的包中，有助于代码的组织和复用

import (
	"flag"
	"fmt"
	"log"
	"os"
	"text/tabwriter"

	"github.com/xincheng1999/counter"
	"github.com/xincheng1999/counter/display"
)

func main() {
	opts := display.Options{}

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
	// create typewirter to format output in tabular format

	totals := counter.Counts{}
	filenames := flag.Args() // get non-flag command-line arguments
	didError := false

	if opts.ShowHeader {
		opts.PrintHeader(wr)
	}

	for _, filename := range filenames {
		counts, err := counter.CountFile(filename) // load file, count lines, words, bytes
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
		counter.GetCounts(os.Stdin).Print(wr, opts)
	}

	if len(filenames) > 1 {
		totals.Print(wr, opts, "total")
	}

	wr.Flush()

	if didError {
		os.Exit(1) // exit with status code 1 if there was any error
	}

}
