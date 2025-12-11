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
	err      error
	idx      int // 添加索引字段，以便在多文件处理时保持结果顺序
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

	ch := CountFiles(filenames)

	result := make([]FileCountResult, len(filenames))

	for res := range ch {
		result[res.idx] = res
	}

	for _, res := range result {
		if res.err != nil {
			didError = true
			fmt.Fprintln(os.Stderr, "counter:", res.err)
			continue // skip this file on error
		}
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

// 返回的FileCountResult是只能读的channel，防止外部代码向channel写入数据
func CountFiles(filenames []string) <-chan FileCountResult {
	ch := make(chan FileCountResult)

	wg := sync.WaitGroup{}
	wg.Add(len(filenames))

	for i, filename := range filenames {
		go func() {
			defer wg.Done()

			res, err := counter.CountFile(filename)

			ch <- FileCountResult{
				counts:   res,
				filename: filename,
				err:      err,
				idx:      i,
			}
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}
