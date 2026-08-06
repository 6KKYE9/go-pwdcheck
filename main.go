// go-pwdcheck：密码强度检测（标准库实现）。
// 从参数、stdin 或交互读取密码，输出长度/字符种类/评分与建议。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	interactive := len(os.Args) < 2

	var pw string
	if interactive {
		fmt.Print("输入密码（不会回显到屏幕之外）: ")
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		pw = strings.TrimRight(line, "\r\n")
	} else {
		pw = strings.Join(os.Args[1:], " ")
	}

	report(pw)
}

type pwdResult struct {
	length   int
	kinds    int
	hasLower bool
	hasUpper bool
	hasDigit bool
	hasSym   bool
	score    int
	level    string
}

func evaluate(pw string) pwdResult {
	var r pwdResult
	r.length = len([]rune(pw))
	for _, c := range pw {
		switch {
		case unicode.IsLower(c):
			r.hasLower = true
		case unicode.IsUpper(c):
			r.hasUpper = true
		case unicode.IsDigit(c):
			r.hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			r.hasSym = true
		}
	}
	for _, b := range []bool{r.hasLower, r.hasUpper, r.hasDigit, r.hasSym} {
		if b {
			r.kinds++
		}
	}

	// 评分：长度(最多 5 分) + 字符种类(每类 1 分)
	if r.length >= 8 {
		r.score++
	}
	if r.length >= 12 {
		r.score++
	}
	if r.length >= 16 {
		r.score++
	}
	if r.length >= 20 {
		r.score++
	}
	if r.length >= 32 {
		r.score++
	}
	r.score += r.kinds

	switch {
	case r.score >= 9:
		r.level = "强"
	case r.score >= 6:
		r.level = "中"
	default:
		r.level = "弱"
	}
	return r
}

func report(pw string) {
	r := evaluate(pw)
	fmt.Println("==== 密码强度报告 ====")
	fmt.Printf("长度      : %d\n", r.length)
	fmt.Printf("小写字母  : %v\n", r.hasLower)
	fmt.Printf("大写字母  : %v\n", r.hasUpper)
	fmt.Printf("数字      : %v\n", r.hasDigit)
	fmt.Printf("符号      : %v\n", r.hasSym)
	fmt.Printf("字符种类  : %d/4\n", r.kinds)
	fmt.Printf("评分      : %d/11\n", r.score)
	fmt.Printf("等级      : %s\n", r.level)

	if r.length < 8 {
		fmt.Println("建议: 至少 8 位，越长越好。")
	}
	if r.kinds < 3 {
		fmt.Println("建议: 混合大小写字母、数字和符号，至少 3 类。")
	}
	if r.length >= 3 && isRepeating(pw) {
		fmt.Println("建议: 避免使用连续重复字符（如 aaa、111）。")
	}
}

func isRepeating(s string) bool {
	runes := []rune(s)
	if len(runes) < 3 {
		return false
	}
	rep := 1
	for i := 1; i < len(runes); i++ {
		if runes[i] == runes[i-1] {
			rep++
			if rep >= 3 {
				return true
			}
		} else {
			rep = 1
		}
	}
	return false
}
