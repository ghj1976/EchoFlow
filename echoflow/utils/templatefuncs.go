package utils

import "github.com/beego/beego/v2/server/web"

func RegisterTemplateFuncs() {
	web.AddFuncMap("seq", seq)
	web.AddFuncMap("add", add)
	web.AddFuncMap("sub", sub)
	web.AddFuncMap("div", div)
	web.AddFuncMap("mul", mul)
}

func seq(start, end int) []int {
	var result []int
	for i := start; i <= end; i++ {
		result = append(result, i)
	}
	return result
}

func add(numbers ...int) int {
	sum := 0
	for _, num := range numbers {
		sum += num
	}
	return sum
}

func sub(a, b int) int {
	return a - b
}

func div(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

func mul(a, b int) int {
	if b == 0 {
		return 0
	}
	return a * b
}
