package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	trim := flag.Bool("trim", false, "先去掉每行首尾空白再判断空行（\"  \" 也算空）")
	collapse := flag.Bool("collapse", false, "连续空行合并成一个，而不是全删")
	keep := flag.Int("keep", 0, "允许最多连续几个空行，0 表示全删")
	flag.Parse()

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := strings.TrimRight(string(data), "\n")
	lines := strings.Split(text, "\n")

	var out []string
	switch {
	case *keep > 0:
		out = Keep(lines, *trim, *keep)
	case *collapse:
		out = Collapse(lines, *trim)
	default:
		out = Drop(lines, *trim)
	}

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, l := range out {
		fmt.Fprintln(w, l)
	}
}
