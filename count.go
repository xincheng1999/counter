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

func GetCounts(f io.ReadSeeker) Counts {
	const offsetStart = 0 //文件开头位置, avoid magic number

	lines := CountLines(f)
	f.Seek(offsetStart, io.SeekStart) //将文件偏移量重置到文件开头
	words := CountWords(f)
	f.Seek(offsetStart, io.SeekStart) //将文件偏移量重置到文件开头
	bytes := CountBytes(f)

	return Counts{
		Lines: lines,
		Words: words,
		Bytes: bytes,
	}
}

func CountFile(filename string) (Counts, error) {
	file, err := os.Open(filename) //os.Open打开一个文件，返回一个文件句柄和一个错误，该文件句柄是一个io.Reader接口类型
	// 文件描述符包含一个offset，即文件下次读取或写入的位置
	if err != nil {
		return Counts{}, err //返回一个空的Counts结构体和错误
	}
	defer file.Close() //确保文件在函数结束时关闭

	counts := GetCounts(file)
	return counts, nil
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
