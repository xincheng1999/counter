package display

import (
	"fmt"
	"io"
	"strings"
)

// 变量名首字母小写，表示私有字段，外部包无法直接访问
// 采用args字段封装显示选项，避免与显式参数结构体重复定义
// 初始化后只能通过display.Options提供的方法访问这些选项, 保持封装性
type Options struct {
	args NewOptionsArgs
}

type NewOptionsArgs struct {
	ShowLines  bool
	ShowWords  bool
	ShowBytes  bool
	ShowHeader bool
}

// 构造函数，采用New前缀，返回Options结构体实例，初始化后外部不能访问私有字段
func NewOptions(args NewOptionsArgs) Options {
	return Options{
		args: args,
	}
}

func (d Options) ShouldShowHeader() bool {
	return d.args.ShowHeader
}

func (d Options) ShouldShowLines() bool {
	if !d.args.ShowLines && !d.args.ShowWords && !d.args.ShowBytes {
		return true
	}
	return d.args.ShowLines
}

func (d Options) ShouldShowWords() bool {
	if !d.args.ShowLines && !d.args.ShowWords && !d.args.ShowBytes {
		return true
	}
	return d.args.ShowWords
}

func (d Options) ShouldShowBytes() bool {
	if !d.args.ShowLines && !d.args.ShowWords && !d.args.ShowBytes {
		return true
	}
	return d.args.ShowBytes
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
