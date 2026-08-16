package main

import "strings"

// isBlank 判断一行是不是「空白」：默认只看是不是空串，
// 开了 trim 则去掉首尾空格后再判断（"  " 也算空行）。
func isBlank(line string, trim bool) bool {
	if trim {
		return strings.TrimSpace(line) == ""
	}
	return line == ""
}

// Drop 删掉所有空行。trim 控制是否先把首尾空白剥掉再判断。
func Drop(lines []string, trim bool) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if isBlank(l, trim) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// Collapse 把连续空行合并成一个。有意思的是它和 Drop 的区别：
// Drop 是全删，Collapse 是「最多留一个」，段落分隔还能保住。
func Collapse(lines []string, trim bool) []string {
	out := make([]string, 0, len(lines))
	prevBlank := false
	for _, l := range lines {
		b := isBlank(l, trim)
		if b {
			if prevBlank {
				continue
			}
			prevBlank = true
			out = append(out, l)
			continue
		}
		prevBlank = false
		out = append(out, l)
	}
	return out
}

// Keep 删除空行但允许最多 keep 个连续空行。keep=0 等同 Drop。
func Keep(lines []string, trim bool, keep int) []string {
	if keep <= 0 {
		return Drop(lines, trim)
	}
	out := make([]string, 0, len(lines))
	run := 0
	for _, l := range lines {
		if isBlank(l, trim) {
			if run < keep {
				out = append(out, l)
				run++
			}
			continue
		}
		run = 0
		out = append(out, l)
	}
	return out
}
