package main

import (
	"bufio"
	"io"
	"os"
)

type Counts struct {
	Lines int
	Words int
	Bytes int
}

func CountFile(filename string) (Counts, error) {
	file, err := os.Open(filename) //os.Open打开一个文件，返回一个文件句柄和一个错误，该文件句柄是一个io.Reader接口类型
	if err != nil {
		return Counts{}, err //返回一个空的Counts结构体和错误
	}
	defer file.Close() //确保文件在函数结束时关闭

	lines := CountLines(file)
	words := CountWords(file)
	bytes := CountBytes(file)
	return Counts{
		Lines: lines,
		Words: words,
		Bytes: bytes,
	}, nil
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

func CountLines(r io.Reader) int {
	linesCount := 0

	reader := bufio.NewReader(r)
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			break
		}

		if r == '\n' {
			linesCount++
		}
	}

	return linesCount
}

func CountBytes(r io.Reader) int {
	byteCount, _ := io.Copy(io.Discard, r)
	return int(byteCount)
}
