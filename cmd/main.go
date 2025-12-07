package main

// 将主代码放在专门的cmd目录下，将共享代码放在项目根目录下的包中，有助于代码的组织和复用

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"text/tabwriter"

	"github.com/xincheng1999/counter"
	"github.com/xincheng1999/counter/display"
)

type FileCountResult struct {
	counts   counter.Counts
	filename string
}

func main() {
	args := display.NewOptionsArgs{}

	flag.BoolVar(&args.ShowLines,
		"l",
		false,
		"Used to toggle whether or not to show line count",
	)

	flag.BoolVar(&args.ShowWords,
		"w",
		false,
		"Used to toggle whether or not to show word count",
	)

	flag.BoolVar(&args.ShowBytes,
		"c",
		false,
		"Used to toggle whether or not to show byte count",
	)

	flag.BoolVar(&args.ShowHeader,
		"header",
		false,
		"Used to toggle whether or not to show column headers",
	)

	flag.Parse() // parse command-line flags

	opts := display.NewOptions(args)
	// 构造 display.Options 结构体实例，封装显示选项

	log.SetFlags(0)

	wr := tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', tabwriter.AlignRight)
	// create typewirter to format output in tabular format

	totals := counter.Counts{}
	filenames := flag.Args() // get non-flag command-line arguments
	didError := false

	if opts.ShouldShowHeader() {
		opts.PrintHeader(wr)
	}

	wg := sync.WaitGroup{} // 创建sync.WaitGroup来等待所有goroutine完成
	wg.Add(len(filenames))

	ch := make(chan FileCountResult) // 要解除channel写入后的阻塞，需要从channel中读取数据

	for _, filename := range filenames {
		go func() { // anonymous function
			defer wg.Done() // ensure wg.Done() is called when the function exits

			counts, err := counter.CountFile(filename) // load file, count lines, words, bytes
			if err != nil {
				didError = true
				fmt.Fprintln(os.Stderr, "counter:", err) //print error message to standard error
				return
			}

			ch <- FileCountResult{
				counts:   counts,
				filename: filename,
			}
		}()
	}

	go func() {
		wg.Wait() // wait for all goroutines to finish
		close(ch) // close the channel after all goroutines are done
	}()

	for res := range ch {
		totals.Add(res.counts)
		res.counts.Print(wr, opts, res.filename)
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
