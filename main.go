package main

import (
	"bufio"
	"fmt"
	"io"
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

func CountWordsInFile(filename string) (int, error) {
	file, err := os.Open(filename) //os.Open打开一个文件，返回一个文件句柄和一个错误，该文件句柄是一个io.Reader接口类型
	if err != nil {
		return 0, err
	}
	defer file.Close() //确保文件在函数结束时关闭

	return CountWords(file), nil
}

func CountWords(file io.Reader) int { //io.Reader接口类型，可以接受任何实现了Read方法的类型
	wordCount := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		wordCount++
	}

	return wordCount
}
