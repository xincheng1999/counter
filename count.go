package counter

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/xincheng1999/counter/display"
)

type Counts struct { // Counts结构体用于存储统计的file行数、单词数和字节数
	lines int
	words int
	bytes int
}

// Add will modify the receiver Counts by adding the values from other Counts
func (c *Counts) Add(other Counts) {
	c.lines += other.lines
	c.words += other.words
	c.bytes += other.bytes
}

func (c Counts) Print(w io.Writer, opts display.Options, suffixes ...string) {
	// methods根据receiver类型来区分，这里是Counts类型，io.Writer接口类型，可以接受任何实现了Write方法的类型
	// variadic parameter filenames allows zero or more string arguments, and should be the last parameter
	temp := []string{}

	if opts.ShouldShowLines() {
		temp = append(temp, strconv.Itoa(c.lines))
	}

	if opts.ShouldShowWords() {
		temp = append(temp, strconv.Itoa(c.words))
	}

	if opts.ShouldShowBytes() {
		temp = append(temp, strconv.Itoa(c.bytes))
	}

	line := strings.Join(temp, "\t") + "\t"

	fmt.Fprintf(w, "%s", line)

	suffixStr := strings.Join(suffixes, " ")

	if suffixStr != "" {
		fmt.Fprintf(w, " %s", suffixStr)
	}
	fmt.Fprint(w, "\n")
}

func GetCounts(f io.Reader) Counts {
	bytesReader, bytesWriter := io.Pipe()
	wordsReader, wordsWriter := io.Pipe()
	linesReader, linesWriter := io.Pipe()

	w := io.MultiWriter(bytesWriter, wordsWriter, linesWriter)

	chBytes := make(chan int)
	chWords := make(chan int)
	chLines := make(chan int)

	go func() {
		defer close(chBytes)
		chBytes <- CountBytes(bytesReader)
	}()

	go func() {
		defer close(chWords)
		chWords <- CountWords(wordsReader)
	}()

	go func() {
		defer close(chLines)
		chLines <- CountLines(linesReader)
	}()

	io.Copy(w, f)
	bytesWriter.Close()
	wordsWriter.Close()
	linesWriter.Close()

	bytesCount := <-chBytes
	wordsCount := <-chWords
	linesCount := <-chLines

	return Counts{
		lines: linesCount,
		words: wordsCount,
		bytes: bytesCount,
	}
}

// 从io.Reader接口类型中读取数据，统计行数、单词数和字节数，并返回Counts结构体
func GetCountsSinglePass(f io.Reader) Counts {
	res := Counts{}

	isInsideWord := false

	reader := bufio.NewReader(f)

	for {
		r, size, err := reader.ReadRune()
		if err != nil {
			break
		}

		res.bytes += size

		if r == '\n' {
			res.lines++
		}

		isSpace := unicode.IsSpace(r)
		if !isSpace && !isInsideWord {
			res.words++
			isInsideWord = true
		}
		isInsideWord = !isSpace
	}

	return res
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
