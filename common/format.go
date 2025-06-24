package common

import (
	"regexp"
	"strings"
)

// FormatDeclarator 用于美化函数声明字符串，修复形如 "intx" 变成 "int x" 的类型与变量名粘连问题。
// 例如：输入 "add(inta,intb)"，输出 "add(int a, int b)"。
// 具体做法是分割函数名和参数列表，然后针对参数逐一处理。
func FormatDeclarator(raw string) string {
	openParen := strings.Index(raw, "(")
	closeParen := strings.LastIndex(raw, ")")
	if openParen == -1 || closeParen == -1 || closeParen <= openParen {
		// 参数列表格式不正确，直接返回原字符串
		return raw
	}

	funcName := strings.TrimSpace(raw[:openParen])
	paramPart := raw[openParen+1 : closeParen]

	// 拆分参数列表，逐个调用插入空格的辅助函数修正格式
	params := strings.Split(paramPart, ",")
	for i, param := range params {
		params[i] = insertSpaceBetweenTypeAndName(strings.TrimSpace(param))
	}

	// 拼接修正后的参数列表
	return funcName + "(" + strings.Join(params, ", ") + ")"
}

// insertSpaceBetweenTypeAndName 尝试在类型和变量名之间插入空格，修复类似 "intx" → "int x" 的情况。
// 同时支持指针类型修正，如 "int*ptr" → "int* ptr"。
func insertSpaceBetweenTypeAndName(param string) string {
	// 正则捕获：类型（字母、数字、下划线，后面可带一个*），变量名（字母、数字、下划线）
	re := regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*\*?)([a-zA-Z_][a-zA-Z0-9_]*)$`)
	matches := re.FindStringSubmatch(param)
	if len(matches) == 3 {
		// 拼接类型和变量名，中间加一个空格
		return matches[1] + " " + matches[2]
	}
	// 不符合格式，返回原字符串
	return param
}

// FormatParameters 格式化函数参数列表字符串，输入形如 "(inta,intb)"，输出 "(int a, int b)"。
// 该函数专门针对参数列表整体字符串做处理，调用正则表达式修正类型与变量名间的空格。
func FormatParameters(paramStr string) string {
	if len(paramStr) < 2 || paramStr[0] != '(' || paramStr[len(paramStr)-1] != ')' {
		return paramStr
	}

	content := paramStr[1 : len(paramStr)-1]
	if len(content) == 0 {
		return "()"
	}

	parts := strings.Split(content, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		// 下面正则只在类型后面跟着变量名的情况下插入空格
		// 类型部分：允许字母、数字、下划线、指针(*)、数组([])、泛型(<>)、点(.)
		// 变量名部分：以字母或下划线开头，后面跟字母数字下划线
		re := regexp.MustCompile(`^([a-zA-Z0-9_\*\[\]\.<>,]+)([a-zA-Z_][a-zA-Z0-9_]*)$`)
		if re.MatchString(part) {
			parts[i] = re.ReplaceAllString(part, "$1 $2")
		} else {
			// 不符合规则的不改
			parts[i] = part
		}
	}

	return "(" + strings.Join(parts, ", ") + ")"
}
