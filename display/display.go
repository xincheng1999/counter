package display

import (
	"fmt"
	"io"
	"strings"
)

type Options struct {
	ShowLines  bool
	ShowWords  bool
	ShowBytes  bool
	ShowHeader bool
}

func (d Options) ShouldShowLines() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowLines
}

func (d Options) ShouldShowWords() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowWords
}

func (d Options) ShouldShowBytes() bool {
	if !d.ShowLines && !d.ShowWords && !d.ShowBytes {
		return true
	}
	return d.ShowBytes
}

func (d Options) PrintHeader(w io.Writer) {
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
